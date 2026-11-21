package discovery

const (
	DefaultDiscoveryPort = 9999
	DefaultMulticastIPv4 = "239.255.42.99"
	DefaultMulticastIPv6 = "ff02::4299"

	MsgDiscover = "DISCOVER"
	MsgAnnounce = "ANNOUNCE"
	MsgWhoHas   = "WHO_HAS"
	MsgFound    = "FOUND"
)

// DiscoveryMessage is the standard JSON datagram exchanged over UDP.
type DiscoveryMessage struct {
	Type     string   `json:"type"`                // DISCOVER, ANNOUNCE, WHO_HAS, FOUND
	NodeID   string   `json:"node_id,omitempty"`   // Human/host identifier
	HTTPPort int      `json:"http_port,omitempty"` // Web/REST portal port
	Bitmons  []string `json:"bitmons,omitempty"`   // Names or hex IDs of resident creatures
	Target   string   `json:"target,omitempty"`    // Creature queried in WHO_HAS or confirmed in FOUND
	Address  string   `json:"address,omitempty"`   // Responding IP address (populated by scanner)
}
