package discovery

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// Beacon handles listening for LAN discovery queries and broadcasting node presence.
type Beacon struct {
	nodeID         string
	httpPort       int
	bitmonProvider func() []string
	conn           *net.UDPConn
	stopChan       chan struct{}
	wg             sync.WaitGroup
	mu             sync.Mutex
	running        bool
}

// NewBeacon creates a new discovery beacon.
func NewBeacon(nodeID string, httpPort int, bitmonProvider func() []string) *Beacon {
	if bitmonProvider == nil {
		bitmonProvider = func() []string { return nil }
	}
	return &Beacon{
		nodeID:         nodeID,
		httpPort:       httpPort,
		bitmonProvider: bitmonProvider,
		stopChan:       make(chan struct{}),
	}
}

// Start begins listening on the specified UDP port.
// It joins the multicast group (DefaultMulticastIPv4) while simultaneously
// receiving unicast and broadcast datagrams on that port.
func (b *Beacon) Start(port int) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.running {
		return nil
	}

	mcastAddr := &net.UDPAddr{
		IP:   net.ParseIP(DefaultMulticastIPv4),
		Port: port,
	}

	// Try multicast socket first (receives Multicast + Broadcast + Unicast on Linux/Windows)
	conn, err := net.ListenMulticastUDP("udp4", nil, mcastAddr)
	if err != nil {
		// Fallback to standard UDP listener
		addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("0.0.0.0:%d", port))
		if err != nil {
			return err
		}
		conn, err = net.ListenUDP("udp", addr)
		if err != nil {
			return err
		}
	}

	b.conn = conn
	b.running = true
	b.stopChan = make(chan struct{})

	b.wg.Add(1)
	go b.listenLoop()

	return nil
}

// Stop terminates the UDP listener.
func (b *Beacon) Stop() {
	b.mu.Lock()
	if !b.running {
		b.mu.Unlock()
		return
	}
	b.running = false
	close(b.stopChan)
	if b.conn != nil {
		b.conn.Close()
	}
	b.mu.Unlock()

	b.wg.Wait()
}

func (b *Beacon) listenLoop() {
	defer b.wg.Done()
	buf := make([]byte, 2048)

	for {
		select {
		case <-b.stopChan:
			return
		default:
		}

		b.conn.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		n, remoteAddr, err := b.conn.ReadFromUDP(buf)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				continue
			}
			// Connection closed or broken
			return
		}

		if n == 0 {
			continue
		}

		var msg DiscoveryMessage
		if err := json.Unmarshal(buf[:n], &msg); err != nil {
			// Ignore foreign/malformed UDP packets gracefully
			continue
		}

		switch msg.Type {
		case MsgDiscover:
			b.handleDiscover(remoteAddr)
		case MsgWhoHas:
			b.handleWhoHas(remoteAddr, msg.Target)
		}
	}
}

func (b *Beacon) handleDiscover(remoteAddr *net.UDPAddr) {
	resp := DiscoveryMessage{
		Type:     MsgAnnounce,
		NodeID:   b.nodeID,
		HTTPPort: b.httpPort,
		Bitmons:  b.bitmonProvider(),
	}
	data, err := json.Marshal(resp)
	if err == nil {
		b.conn.WriteToUDP(data, remoteAddr)
	}
}

func (b *Beacon) handleWhoHas(remoteAddr *net.UDPAddr, target string) {
	if target == "" {
		return
	}
	target = strings.TrimSpace(strings.ToLower(target))
	for _, mon := range b.bitmonProvider() {
		if strings.ToLower(mon) == target {
			resp := DiscoveryMessage{
				Type:     MsgFound,
				NodeID:   b.nodeID,
				HTTPPort: b.httpPort,
				Target:   mon,
				Bitmons:  b.bitmonProvider(),
			}
			data, err := json.Marshal(resp)
			if err == nil {
				b.conn.WriteToUDP(data, remoteAddr)
			}
			return
		}
	}
}

func broadcastDatagram(conn *net.UDPConn, data []byte, broadcastPort int) {
	// 1. Broadcast global limitado (255.255.255.255)
	bcastAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("255.255.255.255:%d", broadcastPort))
	if err == nil {
		conn.WriteToUDP(data, bcastAddr)
	}

	// 2. Multicast IPv4 (239.255.42.99)
	mcastAddr, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", DefaultMulticastIPv4, broadcastPort))
	if err == nil {
		conn.WriteToUDP(data, mcastAddr)
	}

	// 3. Broadcasts direcionados por interface de rede
	ifaces, _ := net.Interfaces()
	for _, iface := range ifaces {
		if (iface.Flags&net.FlagUp) == 0 || (iface.Flags&net.FlagBroadcast) == 0 {
			continue
		}
		addrs, _ := iface.Addrs()
		for _, addr := range addrs {
			if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP.To4() != nil {
				ip := ipNet.IP.To4()
				mask := ipNet.Mask
				if len(mask) == 4 {
					bcastIP := net.IPv4(
						ip[0]|^mask[0],
						ip[1]|^mask[1],
						ip[2]|^mask[2],
						ip[3]|^mask[3],
					)
					dst, err := net.ResolveUDPAddr("udp", fmt.Sprintf("%s:%d", bcastIP.String(), broadcastPort))
					if err == nil {
						conn.WriteToUDP(data, dst)
					}
				}
			}
		}
	}
}

// ScanLAN broadcasts DISCOVER across local network interfaces and collects replies.
func ScanLAN(broadcastPort int, timeout time.Duration) ([]DiscoveryMessage, error) {
	laddr, err := net.ResolveUDPAddr("udp", ":0")
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	req := DiscoveryMessage{Type: MsgDiscover}
	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	broadcastDatagram(conn, reqData, broadcastPort)

	var results []DiscoveryMessage
	seen := make(map[string]bool)
	deadline := time.Now().Add(timeout)
	buf := make([]byte, 2048)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		conn.SetReadDeadline(time.Now().Add(remaining))
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			break
		}

		var resp DiscoveryMessage
		if err := json.Unmarshal(buf[:n], &resp); err != nil {
			continue
		}

		if resp.Type != MsgAnnounce {
			continue
		}

		ipStr := remoteAddr.IP.String()
		resp.Address = ipStr
		key := fmt.Sprintf("%s:%d", ipStr, resp.HTTPPort)
		if !seen[key] {
			seen[key] = true
			results = append(results, resp)
		}
	}

	return results, nil
}

// LocateBitmon sends a WHO_HAS query across the LAN and returns the first node that confirms residency.
func LocateBitmon(targetNameOrID string, broadcastPort int, timeout time.Duration) (*DiscoveryMessage, error) {
	laddr, err := net.ResolveUDPAddr("udp", ":0")
	if err != nil {
		return nil, err
	}

	conn, err := net.ListenUDP("udp", laddr)
	if err != nil {
		return nil, err
	}
	defer conn.Close()

	req := DiscoveryMessage{
		Type:   MsgWhoHas,
		Target: targetNameOrID,
	}
	reqData, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	broadcastDatagram(conn, reqData, broadcastPort)

	deadline := time.Now().Add(timeout)
	buf := make([]byte, 2048)

	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			break
		}
		conn.SetReadDeadline(time.Now().Add(remaining))
		n, remoteAddr, err := conn.ReadFromUDP(buf)
		if err != nil {
			break
		}

		var resp DiscoveryMessage
		if err := json.Unmarshal(buf[:n], &resp); err != nil {
			continue
		}

		if resp.Type == MsgFound {
			resp.Address = remoteAddr.IP.String()
			return &resp, nil
		}
	}

	return nil, nil
}
