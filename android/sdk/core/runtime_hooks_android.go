package core

import (
	"encoding/base64"
	"log"
	"strings"
	"sync"

	"gomaton.dev/sdk/internal/bridge"
	"gomaton.dev/sdk/internal/scriptalert"
)

func FloatwinPatch() {
	if result, ok := bridge.Exec("window.prepare"); !ok {
		log.Printf("overlay context: %s", result)
	}
}

var engine struct {
	sync.RWMutex
	generation uint32
}

func RhingInit(dexPath string) {
	engine.Lock()
	defer engine.Unlock()
	result, generation, ok := bridge.ExecAt("rhino.load "+base64.StdEncoding.EncodeToString([]byte(dexPath)), 0)
	if !ok {
		log.Printf("Rhino initialization: %s", result)
		return
	}
	engine.generation = generation
}
func externalEval(contextID, source string, generation uint32) string {
	if contextID == "" {
		contextID = "__TEMP__"
	}
	encode := base64.StdEncoding.EncodeToString
	reply, _, ok := bridge.ExecAt("rhino.call "+encode([]byte(contextID))+" "+encode([]byte(source)), generation)
	if !ok {
		return reply
	}
	data, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(reply, "ok "))
	if err != nil {
		return "err " + err.Error()
	}
	return string(data)
}
func AlertCallback(i int) { scriptalert.Complete(i) }
