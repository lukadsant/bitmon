package portal

import (
	"fmt"
	"net"
)

// GetLocalIP descobre o endereço IPv4 não-loopback da máquina na rede local
func GetLocalIP() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", fmt.Errorf("failed to list network interfaces: %w", err)
	}

	var candidate string

	for _, iface := range interfaces {
		// Pular interfaces inativas ou loopback
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			if ip == nil || ip.IsLoopback() {
				continue
			}

			ipv4 := ip.To4()
			if ipv4 == nil {
				continue
			}

			// Dá preferência a endereços de rede local privada (192.168.x.x, 10.x.x.x, 172.16-31.x.x)
			if ipv4[0] == 192 && ipv4[1] == 168 {
				return ipv4.String(), nil
			}
			if ipv4[0] == 10 {
				return ipv4.String(), nil
			}
			if ipv4[0] == 172 && (ipv4[1] >= 16 && ipv4[1] <= 31) {
				return ipv4.String(), nil
			}

			if candidate == "" {
				candidate = ipv4.String()
			}
		}
	}

	if candidate != "" {
		return candidate, nil
	}

	// Fallback UDP probe se as interfaces não tiverem IP direto óbvio
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err == nil {
		defer conn.Close()
		localAddr := conn.LocalAddr().(*net.UDPAddr)
		return localAddr.IP.String(), nil
	}

	return "127.0.0.1", nil
}

// ListenWithFallback tenta vincular à porta preferencial. Se a porta estiver em uso,
// tenta sequencialmente as próximas portas até maxAttempts vezes antes de falhar.
func ListenWithFallback(preferredPort int, maxAttempts int) (net.Listener, int, error) {
	if maxAttempts <= 0 {
		maxAttempts = 1
	}

	var lastErr error
	for offset := 0; offset <= maxAttempts; offset++ {
		targetPort := preferredPort + offset
		if targetPort > 65535 {
			break
		}

		addr := fmt.Sprintf(":%d", targetPort)
		listener, err := net.Listen("tcp", addr)
		if err == nil {
			return listener, targetPort, nil
		}
		lastErr = err
	}

	return nil, 0, fmt.Errorf("portal: could not bind port %d (tested %d ports): %w", preferredPort, maxAttempts, lastErr)
}
