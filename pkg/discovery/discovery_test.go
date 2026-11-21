package discovery

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

func TestDiscoveryProtocol_Serialization(t *testing.T) {
	msg := DiscoveryMessage{
		Type:     MsgAnnounce,
		NodeID:   "WSL2-Node",
		HTTPPort: 8081,
		Bitmons:  []string{"Draco", "Koffy"},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("Marshal failed: %v", err)
	}

	var parsed DiscoveryMessage
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if parsed.Type != MsgAnnounce || parsed.NodeID != "WSL2-Node" || parsed.HTTPPort != 8081 {
		t.Errorf("Unexpected values: %+v", parsed)
	}
	if len(parsed.Bitmons) != 2 || parsed.Bitmons[0] != "Draco" {
		t.Errorf("Bitmons slice mismatch: %v", parsed.Bitmons)
	}
}

func TestBeacon_LoopbackScan(t *testing.T) {
	// Start beacon on an ephemeral or test port, e.g., 19999 to avoid colliding with 9999 in tests
	testPort := 19999
	b := NewBeacon("TestNode", 8081, func() []string {
		return []string{"Draco", "0x12345678"}
	})

	if err := b.Start(testPort); err != nil {
		t.Fatalf("Failed to start beacon: %v", err)
	}
	defer b.Stop()

	// Direct UDP query to 127.0.0.1:19999
	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: testPort,
	})
	if err != nil {
		t.Fatalf("DialUDP failed: %v", err)
	}
	defer conn.Close()

	req := DiscoveryMessage{Type: MsgDiscover}
	reqBytes, _ := json.Marshal(req)
	_, err = conn.Write(reqBytes)
	if err != nil {
		t.Fatalf("Failed to send discovery query: %v", err)
	}

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 2048)
	n, _, err := conn.ReadFrom(buf)
	if err != nil {
		t.Fatalf("Failed to read beacon reply: %v", err)
	}

	var resp DiscoveryMessage
	if err := json.Unmarshal(buf[:n], &resp); err != nil {
		t.Fatalf("Failed to decode reply: %v", err)
	}

	if resp.Type != MsgAnnounce {
		t.Errorf("Expected type ANNOUNCE, got %s", resp.Type)
	}
	if resp.NodeID != "TestNode" || resp.HTTPPort != 8081 {
		t.Errorf("Unexpected node metadata: %+v", resp)
	}
	if len(resp.Bitmons) != 2 || resp.Bitmons[0] != "Draco" {
		t.Errorf("Unexpected bitmon list: %v", resp.Bitmons)
	}
}

func TestBeacon_LocateQuery(t *testing.T) {
	testPort := 19998
	b := NewBeacon("LocateNode", 8082, func() []string {
		return []string{"Sparky", "0xAABBCCDD"}
	})

	if err := b.Start(testPort); err != nil {
		t.Fatalf("Failed to start beacon: %v", err)
	}
	defer b.Stop()

	conn, err := net.DialUDP("udp", nil, &net.UDPAddr{
		IP:   net.IPv4(127, 0, 0, 1),
		Port: testPort,
	})
	if err != nil {
		t.Fatalf("DialUDP failed: %v", err)
	}
	defer conn.Close()

	// Query for existing creature Sparky (case-insensitive)
	req := DiscoveryMessage{
		Type:   MsgWhoHas,
		Target: "sparky",
	}
	reqBytes, _ := json.Marshal(req)
	conn.Write(reqBytes)

	conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 2048)
	n, _, err := conn.ReadFrom(buf)
	if err != nil {
		t.Fatalf("Failed to read reply: %v", err)
	}

	var resp DiscoveryMessage
	json.Unmarshal(buf[:n], &resp)
	if resp.Type != MsgFound || !strings.EqualFold(resp.Target, "sparky") {
		t.Errorf("Expected FOUND sparky, got %+v", resp)
	}

	// Query for non-existent creature
	reqNotFound := DiscoveryMessage{
		Type:   MsgWhoHas,
		Target: "MissingMon",
	}
	reqBytesNF, _ := json.Marshal(reqNotFound)
	conn.Write(reqBytesNF)

	// Should not receive a reply or receive a NOT_FOUND message
	conn.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	n2, _, err2 := conn.ReadFrom(buf)
	if err2 == nil {
		var resp2 DiscoveryMessage
		json.Unmarshal(buf[:n2], &resp2)
		if resp2.Type == MsgFound {
			t.Errorf("Should not have FOUND MissingMon: %+v", resp2)
		}
	}
}

func TestScanLAN_FiltersNonAnnounceDatagrams(t *testing.T) {
	testPort := 19997

	// Start a socket mimicking a rogue node sending a DISCOVER datagram on the same port
	laddr, _ := net.ResolveUDPAddr("udp", fmt.Sprintf("0.0.0.0:%d", testPort))
	serverConn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		t.Fatalf("ListenUDP failed: %v", err)
	}
	defer serverConn.Close()

	// In a goroutine, when receiving any packet, send back a DISCOVER request instead of ANNOUNCE
	go func() {
		buf := make([]byte, 1024)
		n, remoteAddr, err := serverConn.ReadFromUDP(buf)
		if err == nil && n > 0 {
			rogueMsg := DiscoveryMessage{Type: MsgDiscover}
			rogueBytes, _ := json.Marshal(rogueMsg)
			serverConn.WriteToUDP(rogueBytes, remoteAddr)
		}
	}()

	results, err := ScanLAN(testPort, 200*time.Millisecond)
	if err != nil {
		t.Fatalf("ScanLAN failed: %v", err)
	}

	for _, res := range results {
		if res.Type != MsgAnnounce {
			t.Errorf("ScanLAN must only return ANNOUNCE datagrams, got: %+v", res)
		}
	}
}

func TestBeacon_MulticastDiscovery(t *testing.T) {
	testPort := 19998
	b := NewBeacon("MulticastNode", 8081, func() []string {
		return []string{"Draco"}
	})

	if err := b.Start(testPort); err != nil {
		t.Fatalf("Failed to start beacon: %v", err)
	}
	defer b.Stop()

	// Dial multicast address
	mcastAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", DefaultMulticastIPv4, testPort))
	if err != nil {
		t.Fatalf("ResolveUDPAddr failed: %v", err)
	}

	laddr, _ := net.ResolveUDPAddr("udp", ":0")
	clientConn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		t.Fatalf("ListenUDP failed: %v", err)
	}
	defer clientConn.Close()

	// Send DISCOVER via Multicast
	req := DiscoveryMessage{Type: MsgDiscover}
	reqData, _ := json.Marshal(req)
	_, err = clientConn.WriteToUDP(reqData, mcastAddr)
	if err != nil {
		t.Fatalf("WriteToUDP multicast failed: %v", err)
	}

	// Expect ANNOUNCE reply
	buf := make([]byte, 1024)
	clientConn.SetReadDeadline(time.Now().Add(1 * time.Second))
	n, _, err := clientConn.ReadFromUDP(buf)
	if err != nil {
		t.Fatalf("ReadFromUDP failed: %v", err)
	}

	var resp DiscoveryMessage
	if err := json.Unmarshal(buf[:n], &resp); err != nil {
		t.Fatalf("Unmarshal failed: %v", err)
	}

	if resp.Type != MsgAnnounce || resp.NodeID != "MulticastNode" {
		t.Errorf("Unexpected reply from multicast discover: %+v", resp)
	}
}






