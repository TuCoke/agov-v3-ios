package main

import "C"
import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"github.com/Dasongzi1366/AutoGo/core/runtimeenv"
	"net/http"
	"os"
	"strings"
	"time"
)

//go:embed roots.pem
var rootsPEM []byte

func enableGlobalHTTPSFallback() {
	setGODEBUGFlag("x509usefallbackroots=1")

	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(rootsPEM) {
		panic("failed to load embedded root certificates")
	}

	func() {
		defer func() {
			_ = recover()
		}()
		x509.SetFallbackRoots(pool)
	}()

	defaultTransport, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return
	}

	transport := defaultTransport.Clone()
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = &tls.Config{}
	} else {
		transport.TLSClientConfig = transport.TLSClientConfig.Clone()
	}
	transport.TLSClientConfig.RootCAs = pool
	http.DefaultTransport = transport
}

func setGODEBUGFlag(flag string) {
	current := os.Getenv("GODEBUG")
	if current == "" {
		os.Setenv("GODEBUG", flag)
		return
	}
	if strings.Contains(current, "x509usefallbackroots=") {
		return
	}
	os.Setenv("GODEBUG", current+","+flag)
}

func chdirToExecutableDir() {
	if len(os.Args) == 0 {
		panic("AutoGo: missing executable path")
	}
	if err := runtimeenv.Prepare(os.Args[0]); err != nil {
		panic(err)
	}
}

//export GoMain
func GoMain() {
	chdirToExecutableDir()
	time.Local = time.FixedZone("CST", 8*3600)
	enableGlobalHTTPSFallback()
	_showUi()
	main()
}
