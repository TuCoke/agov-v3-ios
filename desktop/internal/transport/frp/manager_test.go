package frp

import (
	"strings"
	"testing"
)

func TestDeriveAndCommonConfig(t *testing.T) {
	sk1 := deriveSecretKey("secret-a", "dev-01")
	sk2 := deriveSecretKey("secret-a", "dev-01")
	sk3 := deriveSecretKey("secret-a", "dev-02")
	if len(sk1) != 32 || sk1 != sk2 || sk1 == sk3 {
		t.Fatalf("unexpected secret keys: %q %q %q", sk1, sk2, sk3)
	}

	host, port, err := parseHostPort("1.2.3.4:7000")
	if err != nil || host != "1.2.3.4" || port != 7000 {
		t.Fatalf("parseHostPort: %q %d %v", host, port, err)
	}

	common, err := buildCommonConfig(Options{
		FRPSAddr:    "127.0.0.1:7000",
		FRPSToken:   "agov-cloud-change-me",
		Ticket:      "frp-123",
		RelaySecret: "abc",
		UserID:      "usr-admin",
	})
	if err != nil {
		t.Fatalf("buildCommonConfig: %v", err)
	}
	if common.User != "usr-admin" || common.Metadatas["token"] != "frp-123" {
		t.Fatalf("unexpected common config: %+v", common)
	}
	if k := sanitizeKey("192.168.1.5:5555"); strings.ContainsAny(k, ".:") {
		t.Fatalf("sanitizeKey left invalid chars: %q", k)
	}
}
