//go:build android

package core

import (
	"encoding/binary"
	"errors"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

// '@' names an abstract AF_UNIX socket on Android, not a filesystem path.
const keyboardSocket = "@com.ailin.input.ime.v1"

const (
	keyboardText           byte = 1
	keyboardSetClip        byte = 2
	keyboardGetClip        byte = 3
	keyboardEditorAction   byte = 4
	keyboardFrameHeader         = 17
	keyboardMaxBody             = 4 * 1024 * 1024 // ImeSocketSession.MAX_FRAME_BYTES
	keyboardConnectTimeout      = 250 * time.Millisecond
	keyboardTimeout             = 2 * time.Second
)

var errKeyboardFrameTooLarge = errors.New("keyboard frame body too large")

type keyboardLink struct {
	sync.Mutex
	current    *keyboardConn
	dialDenied bool
}

var externalKeyboard keyboardLink

func getKeyboardConn() *keyboardConn {
	return externalKeyboard.connect(net.DialTimeout)
}

// Dial on demand. A denied caller falls back to the keyboard's broadcast
// interface instead of retrying the same permission failure on every request.
func (link *keyboardLink) connect(dial func(string, string, time.Duration) (net.Conn, error)) *keyboardConn {
	link.Lock()
	defer link.Unlock()
	if c := link.current; c != nil {
		select {
		case <-c.done:
			link.current = nil
		default:
			return c
		}
	}
	if link.dialDenied {
		return nil
	}
	conn, err := dial("unix", keyboardSocket, keyboardConnectTimeout)
	if err != nil {
		link.dialDenied = errors.Is(err, syscall.EACCES) || errors.Is(err, syscall.EPERM)
		return nil
	}
	link.current = openKeyboardConn(conn)
	return link.current
}

type keyboardConn struct {
	conn      net.Conn
	done      chan struct{}
	closeOnce sync.Once
	writeMu   sync.Mutex
	nextID    atomic.Uint64
	// Clipboards can be requested concurrently. Each reply carries its own ID.
	pendingMu sync.Mutex
	pending   map[uint64]chan string
}

func openKeyboardConn(conn net.Conn) *keyboardConn {
	c := &keyboardConn{conn: conn, done: make(chan struct{}), pending: make(map[uint64]chan string)}
	go c.readLoop()
	return c
}

func (c *keyboardConn) close() {
	c.closeOnce.Do(func() {
		_ = c.conn.Close()
		close(c.done)
	})
}

func (c *keyboardConn) readLoop() {
	defer c.close()
	var header [keyboardFrameHeader]byte
	for {
		if _, err := io.ReadFull(c.conn, header[:]); err != nil {
			return
		}
		size := binary.LittleEndian.Uint64(header[:8])
		if size > keyboardMaxBody {
			return
		}
		if header[16] != keyboardGetClip {
			// The keyboard may also publish editor-state events (type 5).
			if _, err := io.CopyN(io.Discard, c.conn, int64(size)); err != nil {
				return
			}
			continue
		}
		body := make([]byte, int(size))
		if _, err := io.ReadFull(c.conn, body); err != nil {
			return
		}
		id := binary.LittleEndian.Uint64(header[8:16])
		c.pendingMu.Lock()
		reply := c.pending[id]
		delete(c.pending, id)
		c.pendingMu.Unlock()
		if reply != nil {
			reply <- string(body)
		}
	}
}

func (c *keyboardConn) send(id uint64, kind byte, text string) error {
	if len(text) > keyboardMaxBody {
		return errKeyboardFrameTooLarge
	}
	var header [keyboardFrameHeader]byte
	binary.LittleEndian.PutUint64(header[:8], uint64(len(text)))
	binary.LittleEndian.PutUint64(header[8:16], id)
	header[16] = kind

	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if err := c.conn.SetWriteDeadline(time.Now().Add(keyboardTimeout)); err != nil {
		c.close()
		return err
	}
	if _, err := c.conn.Write(header[:]); err != nil {
		c.close()
		return err
	}
	if text != "" {
		if _, err := io.WriteString(c.conn, text); err != nil {
			c.close()
			return err
		}
	}
	return nil
}

func (c *keyboardConn) getClipboard() (string, error) {
	id := c.nextID.Add(1)
	reply := make(chan string, 1)
	c.pendingMu.Lock()
	c.pending[id] = reply
	c.pendingMu.Unlock()
	defer func() {
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
	}()

	if err := c.send(id, keyboardGetClip, ""); err != nil {
		return "", err
	}
	timer := time.NewTimer(keyboardTimeout)
	defer timer.Stop()
	select {
	case value := <-reply:
		return value, nil
	case <-c.done:
		// EOF can race the last valid response. Do not discard a queued reply.
		select {
		case value := <-reply:
			return value, nil
		default:
			return "", net.ErrClosed
		}
	case <-timer.C:
		return "", errors.New("keyboard clipboard request timed out")
	}
}
