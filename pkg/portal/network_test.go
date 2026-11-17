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

func TestListenWithFallback(t *testing.T) {
	// 1. Ocupa uma porta propositalmente
	l1, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("failed to bind test listener: %v", err)
	}
	defer l1.Close()

	busyPort := l1.Addr().(*net.TCPAddr).Port

	// 2. Tenta fazer bind na porta ocupada com fallback
	l2, allocatedPort, err := ListenWithFallback(busyPort, 10)
	if err != nil {
		t.Fatalf("ListenWithFallback failed: %v", err)
	}
	defer l2.Close()

	if allocatedPort == busyPort {
		t.Errorf("expected allocated port to differ from busy port %d, got %d", busyPort, allocatedPort)
	}

	if allocatedPort < busyPort || allocatedPort > busyPort+10 {
		t.Errorf("allocated port %d outside expected window [%d, %d]", allocatedPort, busyPort, busyPort+10)
	}
}
