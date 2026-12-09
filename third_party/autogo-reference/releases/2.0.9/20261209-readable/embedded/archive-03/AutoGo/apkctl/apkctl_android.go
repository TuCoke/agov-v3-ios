//go:build android

package apkctl

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/Dasongzi1366/AutoGo/internal/businesspause"
)

const (
	controlAddress   = "127.0.0.1:8989"
	imeEvalContextID = "__apkctl_ime__"

	commandRunJS      = 1
	commandShowUI     = 2
	commandCloseUI    = 3
	commandMoveBall   = 4
	commandSetPID     = 5
	commandAlert      = 6
	commandInputAlert = 7
	commandToast      = 8

	statusOK             = 0
	statusInvalidCommand = 1
	statusInvalidRequest = 2
	statusInternalError  = 3
	statusJSError        = 4
	statusEvent          = 5
	statusEventWait      = 6
	statusBusinessPause  = 7

	lifecycleContextID = "__autogo_lifecycle__"
)

var (
	connMu  sync.Mutex
	conn    net.Conn
	writeMu sync.Mutex

	pendingMu sync.Mutex
	pending   = make(map[uint32]chan response)

	nextMessageID atomic.Uint32

	handlerMu         sync.RWMutex
	messageHandler    func(contextID, message string)
	lifecycleHandlers = make(map[LifecycleEvent]func())
)

type LifecycleEvent string

const (
	EventPause  LifecycleEvent = "pause"
	EventResume LifecycleEvent = "resume"
	EventStop   LifecycleEvent = "stop"
)

type response struct {
	status  int32
	payload []byte
	err     error
}

type jsMessageEvent struct {
	ContextID string
	Message   string
}

func Eval(contextID, script string) string {
	payload := encodeRunJSPayload(contextID, script)
	responsePayload := sendRequest(commandRunJS, payload)
	result, err := decodeStringPayload(responsePayload)
	if err != nil {
		fmt.Fprintln(os.Stderr, "[apkctl][eval-decode]", err)
		return ""
	}
	return result
}

func SetCallback(callback func(contextID, message string)) {
	handlerMu.Lock()
	defer handlerMu.Unlock()
	messageHandler = callback
}

func RegEvent(event LifecycleEvent, callback func()) {
	handlerMu.Lock()
	defer handlerMu.Unlock()
	if callback == nil {
		delete(lifecycleHandlers, event)
		return
	}
	lifecycleHandlers[event] = callback
}

func IsIMEEnabled() bool {
	return evalIME(`
(function() {
    var ime = Packages.com.auto.go.IME.getActiveInstance();
    return ime != null ? "1" : "0";
})();
`) == "1"
}

func GetClipText() string {
	return evalIME(`
(function() {
    importClass(android.content.Context);
    var clipboard = appContext.getSystemService(Context.CLIPBOARD_SERVICE);
    if (clipboard == null || !clipboard.hasPrimaryClip()) {
        return "";
    }
    var clip = clipboard.getPrimaryClip();
    if (clip == null || clip.getItemCount() <= 0) {
        return "";
    }
    var text = clip.getItemAt(0).coerceToText(appContext);
    return text == null ? "" : String(text);
})();
`)
}

func SetClipText(text string) bool {
	return evalIME(fmt.Sprintf(`
(function() {
    importClass(android.content.Context);
    importClass(android.content.ClipData);
    var clipboard = appContext.getSystemService(Context.CLIPBOARD_SERVICE);
    if (clipboard == null) {
        return "0";
    }
    clipboard.setPrimaryClip(ClipData.newPlainText("AutoGo", %s));
    return "1";
})();
`, strconv.Quote(text))) == "1"
}

func KeyAction(code int) {
	evalIME(fmt.Sprintf(`
(function() {
    var ime = Packages.com.auto.go.IME.getActiveInstance();
    if (ime == null) {
        return "";
    }
    ime.sendDownUpKeyEvents(%d);
    return "";
})();
`, code))
}

func InputText(text string) {
	evalIME(fmt.Sprintf(`
(function() {
    var ime = Packages.com.auto.go.IME.getActiveInstance();
    if (ime == null) {
        return "";
    }
    ime.commitText(%s);
    return "";
})();
`, strconv.Quote(text)))
}

func Alert(title, content, btn1Text, btn2Text string) int {
	resultText, err := decodeStringPayload(sendRequest(commandAlert, encodeStringListPayload(
		title,
		content,
		btn1Text,
		btn2Text,
	)))
	if err != nil {
		fmt.Fprintln(os.Stderr, "[apkctl][alert-decode]", err)
		return -1
	}

	index, parseErr := strconv.Atoi(strings.TrimSpace(resultText))
	if parseErr != nil {
		return -1
	}
	return index
}

func InputAlert(title, content, placeholder, defaultText, btn1Text, btn2Text string) (string, bool) {
	resultText, err := decodeStringPayload(sendRequest(commandInputAlert, encodeInputAlertPayload(
		title,
		content,
		placeholder,
		defaultText,
		btn1Text,
		btn2Text,
		0,
	)))
	if err != nil {
		fmt.Fprintln(os.Stderr, "[apkctl][input-decode]", err)
		return "", false
	}
	if resultText == "" {
		return "", false
	}
	if resultText[0] != '1' {
		return "", false
	}
	return resultText[1:], true
}

func Toast(message string, x, y, duration int) {
	sendRequest(commandToast, encodeToastPayload(message, int32(x), int32(y), int32(duration)))
}

func ShowUI(url string) {
	sendRequest(commandShowUI, encodeSingleStringPayload(url))
}

func CloseUI() {
	sendRequest(commandCloseUI, nil)
}

func MoveBall(side, y int) {
	payload := encodeMoveBallPayload(int32(side), int32(y))
	sendRequest(commandMoveBall, payload)
}

func SetPID(pid string) {
	sendRequest(commandSetPID, encodeSingleStringPayload(pid))
}

func ensureConn() (net.Conn, error) {
	connMu.Lock()
	if conn != nil {
		current := conn
		connMu.Unlock()
		return current, nil
	}

	c, err := net.Dial("tcp", controlAddress)
	if err != nil {
		connMu.Unlock()
		return nil, err
	}
	conn = c
	startReader(c)
	connMu.Unlock()
	return c, nil
}

func startReader(c net.Conn) {
	go func() {
		for {
			header := make([]byte, 8)
			if _, err := io.ReadFull(c, header); err != nil {
				closeConn(c, err)
				return
			}

			msgID := binary.BigEndian.Uint32(header[:4])
			bodyLen := binary.BigEndian.Uint32(header[4:8])
			if bodyLen < 4 {
				closeConn(c, fmt.Errorf("invalid response body length: %d", bodyLen))
				return
			}

			body := make([]byte, bodyLen)
			if _, err := io.ReadFull(c, body); err != nil {
				closeConn(c, err)
				return
			}

			status := int32(binary.BigEndian.Uint32(body[:4]))
			payload := append([]byte(nil), body[4:]...)
			if status == statusBusinessPause {
				if len(payload) != 1 || payload[0] > 1 {
					_ = writeFrame(c, msgID, statusInvalidRequest, nil)
				} else {
					businesspause.SetPaused(payload[0] == 1)
					if err := writeFrame(c, msgID, statusOK, payload); err != nil {
						return
					}
				}
				continue
			}
			if status == statusEvent || status == statusEventWait {
				event, err := decodeEventPayload(payload)
				if err != nil {
					closeConn(c, err)
					return
				}
				handleIncomingEvent(c, msgID, status, event)
				continue
			}
			if msgID == 0 {
				closeConn(c, fmt.Errorf("invalid unsolicited frame status: %d", status))
				return
			}

			resp := response{
				status:  status,
				payload: payload,
			}
			deliverResponse(msgID, resp)
		}
	}()
}

func handleIncomingEvent(c net.Conn, msgID uint32, status int32, event jsMessageEvent) {
	if status == statusEventWait {
		go func() {
			err := runEventCallback(event)
			if err != nil {
				_ = writeFrame(c, msgID, statusInternalError, encodeSingleStringPayload(err.Error()))
				return
			}
			_ = writeFrame(c, msgID, statusOK, nil)
		}()
		return
	}

	go func() {
		_ = runEventCallback(event)
	}()
}

func runEventCallback(event jsMessageEvent) (err error) {
	callback := resolveEventCallback(event)
	if callback == nil {
		return nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("event callback panic: %v", recovered)
		}
	}()
	callback()
	return nil
}

func resolveEventCallback(event jsMessageEvent) func() {
	handlerMu.RLock()
	defer handlerMu.RUnlock()

	if event.ContextID == lifecycleContextID {
		return lifecycleHandlers[LifecycleEvent(event.Message)]
	}
	handler := messageHandler
	if handler == nil {
		return nil
	}
	return func() {
		handler(event.ContextID, event.Message)
	}
}

func sendRequest(command int32, payload []byte) []byte {
	c, err := ensureConn()
	if err != nil {
		fmt.Fprintln(os.Stderr, "[apkctl][send]", err)
		return nil
	}

	msgID := nextMessageID.Add(1)
	ch := registerWait(msgID)
	defer unregisterWait(msgID, ch)

	if err := writeFrame(c, msgID, command, payload); err != nil {
		fmt.Fprintln(os.Stderr, "[apkctl][send]", err)
		return nil
	}

	resp, ok := <-ch
	if !ok {
		fmt.Fprintln(os.Stderr, "[apkctl][send]", "apkctl connection closed")
		return nil
	}
	if resp.err != nil {
		fmt.Fprintln(os.Stderr, "[apkctl][send]", resp.err)
		return nil
	}
	if resp.status != statusOK {
		message, decodeErr := decodeStringPayload(resp.payload)
		if decodeErr != nil {
			message = decodeErr.Error()
		}
		if message == "" {
			fmt.Fprintf(os.Stderr, "[apkctl][send] status=%d\n", resp.status)
		} else {
			fmt.Fprintf(os.Stderr, "[apkctl][send] status=%d: %s\n", resp.status, message)
		}
		return nil
	}
	return resp.payload
}

func writeFrame(c net.Conn, msgID uint32, command int32, payload []byte) error {
	writeMu.Lock()
	defer writeMu.Unlock()

	body := make([]byte, 4+len(payload))
	binary.BigEndian.PutUint32(body[:4], uint32(command))
	copy(body[4:], payload)

	header := make([]byte, 8)
	binary.BigEndian.PutUint32(header[:4], msgID)
	binary.BigEndian.PutUint32(header[4:], uint32(len(body)))

	if _, err := c.Write(header); err != nil {
		closeConn(c, err)
		return err
	}
	if _, err := c.Write(body); err != nil {
		closeConn(c, err)
		return err
	}
	return nil
}

func registerWait(msgID uint32) chan response {
	ch := make(chan response, 1)
	pendingMu.Lock()
	pending[msgID] = ch
	pendingMu.Unlock()
	return ch
}

func unregisterWait(msgID uint32, ch chan response) {
	pendingMu.Lock()
	if pending[msgID] == ch {
		delete(pending, msgID)
	}
	pendingMu.Unlock()
}

func deliverResponse(msgID uint32, resp response) {
	pendingMu.Lock()
	ch, ok := pending[msgID]
	if ok {
		delete(pending, msgID)
	}
	pendingMu.Unlock()
	if ok {
		select {
		case ch <- resp:
		default:
		}
		close(ch)
	}
}

func closeConn(c net.Conn, err error) {
	connMu.Lock()
	if conn == c {
		conn = nil
	}
	connMu.Unlock()

	if c != nil {
		_ = c.Close()
	}

	if err == nil {
		err = errors.New("apkctl connection closed")
	}

	pendingMu.Lock()
	current := pending
	pending = make(map[uint32]chan response)
	pendingMu.Unlock()

	for _, ch := range current {
		select {
		case ch <- response{err: err}:
		default:
		}
		close(ch)
	}
}

func encodeRunJSPayload(contextID, script string) []byte {
	var buffer bytes.Buffer
	writeString(&buffer, contextID)
	writeString(&buffer, script)
	return buffer.Bytes()
}

func encodeMoveBallPayload(side, y int32) []byte {
	payload := make([]byte, 8)
	binary.BigEndian.PutUint32(payload[:4], uint32(side))
	binary.BigEndian.PutUint32(payload[4:], uint32(y))
	return payload
}

func encodeToastPayload(message string, x, y, duration int32) []byte {
	var buffer bytes.Buffer
	writeString(&buffer, message)
	_ = binary.Write(&buffer, binary.BigEndian, x)
	_ = binary.Write(&buffer, binary.BigEndian, y)
	_ = binary.Write(&buffer, binary.BigEndian, duration)
	return buffer.Bytes()
}

func encodeInputAlertPayload(title, content, placeholder, defaultText, btn1Text, btn2Text string, flags int32) []byte {
	var buffer bytes.Buffer
	writeString(&buffer, title)
	writeString(&buffer, content)
	writeString(&buffer, placeholder)
	writeString(&buffer, defaultText)
	writeString(&buffer, btn1Text)
	writeString(&buffer, btn2Text)
	_ = binary.Write(&buffer, binary.BigEndian, flags)
	return buffer.Bytes()
}

func encodeSingleStringPayload(value string) []byte {
	var buffer bytes.Buffer
	writeString(&buffer, value)
	return buffer.Bytes()
}

func encodeStringListPayload(values ...string) []byte {
	var buffer bytes.Buffer
	for _, value := range values {
		writeString(&buffer, value)
	}
	return buffer.Bytes()
}

func decodeStringPayload(payload []byte) (string, error) {
	if len(payload) == 0 {
		return "", nil
	}
	if len(payload) < 4 {
		return "", errors.New("invalid string payload")
	}
	length := binary.BigEndian.Uint32(payload[:4])
	if int(length) > len(payload)-4 {
		return "", errors.New("invalid string length")
	}
	return string(payload[4 : 4+length]), nil
}

func decodeEventPayload(payload []byte) (jsMessageEvent, error) {
	reader := bytes.NewReader(payload)
	contextID, err := readString(reader)
	if err != nil {
		return jsMessageEvent{}, err
	}
	message, err := readString(reader)
	if err != nil {
		return jsMessageEvent{}, err
	}
	return jsMessageEvent{
		ContextID: contextID,
		Message:   message,
	}, nil
}

func readString(reader *bytes.Reader) (string, error) {
	var length int32
	if err := binary.Read(reader, binary.BigEndian, &length); err != nil {
		return "", err
	}
	if length < 0 || int(length) > reader.Len() {
		return "", errors.New("invalid string length")
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(reader, data); err != nil {
		return "", err
	}
	return string(data), nil
}

func writeString(buffer *bytes.Buffer, value string) {
	data := []byte(value)
	_ = binary.Write(buffer, binary.BigEndian, int32(len(data)))
	_, _ = buffer.Write(data)
}

func evalIME(script string) string {
	return Eval(imeEvalContextID, script)
}
