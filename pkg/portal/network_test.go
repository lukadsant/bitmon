package portal

import (
	"net"
	"testing"
)

func TestGetLocalIP(t *testing.T) {
	ip, err := GetLocalIP()
	if err != nil {
		t.Fatalf("GetLocalIP failed: %v", err)
	}

	if ip == "" {
		t.Fatalf("expected non-empty IP address")
	}

	parsedIP := net.ParseIP(ip)
	if parsedIP == nil {
		t.Fatalf("expected valid IP address, got: %s", ip)
	}

	// Should not be loopback
	if parsedIP.IsLoopback() {
		t.Errorf("expected non-loopback IP, got: %s", ip)
	}

	// Should be IPv4
	if parsedIP.To4() == nil {
		t.Errorf("expected IPv4 address, got: %s", ip)
	}
}
