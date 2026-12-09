//go:build android

package core

import (
	"encoding/base64"
	"regexp"
)

const keyboardBroadcastPrefix = "am broadcast --user current -a com.ailin.input.ime.COMMAND -p com.ailin.input --es op "

var (
	keyboardBroadcastResult = regexp.MustCompile(`(?m)^[ \t]*Broadcast completed:[ \t]*result=(-?[0-9]+)((?:,[^\r\n]*)?)[ \t]*\r?$`)
	keyboardBroadcastData   = regexp.MustCompile(`(?:^|,)[ \t]*data=(?:"([^"]*)"|([^,\s]+))`)
)

type keyboardResult struct {
	// handled means a backend accepted responsibility. A failed Unix send is
	// still handled: it is not safe to replay it through another backend.
	handled bool
	ok      bool
	text    string
}

func dispatchKeyboard(connect func() *keyboardConn, shell func(string) string, kind byte, value string) keyboardResult {
	if conn := connect(); conn != nil {
		if kind == keyboardGetClip {
			text, err := conn.getClipboard()
			return keyboardResult{handled: true, ok: err == nil, text: text}
		}
		err := conn.send(0, kind, value)
		return keyboardResult{handled: true, ok: err == nil}
	}

	var operation string
	switch kind {
	case keyboardText:
		operation = "text"
	case keyboardSetClip:
		operation = "setclip"
	case keyboardGetClip:
		operation = "getclip"
	case keyboardEditorAction:
		operation = "editor_action"
	default:
		return keyboardResult{}
	}
	command := keyboardBroadcastPrefix + operation
	if kind != keyboardGetClip {
		// Always pass the extra, including for empty text. The Base64 alphabet
		// contains no shell quotes or metacharacters that escape these quotes.
		command += " --es value64 '" + base64.StdEncoding.EncodeToString([]byte(value)) + "'"
	}
	result := keyboardBroadcastResult.FindStringSubmatch(shell(command))
	if result == nil || result[1] != "-1" {
		return keyboardResult{}
	}
	if kind != keyboardGetClip {
		return keyboardResult{handled: true, ok: true}
	}
	fields := keyboardBroadcastData.FindStringSubmatch(result[2])
	if fields == nil {
		return keyboardResult{}
	}
	payload := fields[1] + fields[2] // Only one capture can be present.
	decoded, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return keyboardResult{}
	}
	return keyboardResult{handled: true, ok: true, text: string(decoded)}
}
