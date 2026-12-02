// UDP Multicast & Broadcast Discovery for Bitmon Desktop
// Compatible with pkg/discovery (Port 9999, Multicast 239.255.42.99).

use std::net::{Ipv4Addr, SocketAddr, UdpSocket};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Arc;
use std::thread;
use std::time::Duration;

pub const DISCOVERY_PORT: u16 = 9999;
pub const MULTICAST_IPV4: &str = "239.255.42.99";

#[derive(Debug, Clone)]
pub struct DiscoveredDevice {
    pub node_id: String,
    pub address: String,
    pub http_port: u16,
    pub bitmons: Vec<String>,
    pub b64: Option<String>,
}

fn extract_string_field<'a>(json: &'a str, key: &str) -> Option<&'a str> {
    let pattern = format!("\"{}\"", key);
    let key_pos = json.find(&pattern)?;
    let after_key = &json[key_pos + pattern.len()..];
    let colon_pos = after_key.find(':')?;
    let after_colon = after_key[colon_pos + 1..].trim_start();
    if !after_colon.starts_with('"') {
        return None;
    }
    let rest = &after_colon[1..];
    let end_quote = rest.find('"')?;
    Some(&rest[..end_quote])
}

fn extract_number_field(json: &str, key: &str) -> Option<u64> {
    let pattern = format!("\"{}\"", key);
    let key_pos = json.find(&pattern)?;
    let after_key = &json[key_pos + pattern.len()..];
    let colon_pos = after_key.find(':')?;
    let after_colon = after_key[colon_pos + 1..].trim_start();
    let digits: String = after_colon.chars().take_while(|c| c.is_ascii_digit()).collect();
    digits.parse().ok()
}

fn extract_bitmons_array(json: &str) -> Vec<String> {
    let mut out = Vec::new();
    if let Some(pos) = json.find("\"bitmons\"") {
        let after = &json[pos + 9..];
        if let Some(b_open) = after.find('[') {
            if let Some(b_close) = after[b_open..].find(']') {
                let inside = &after[b_open + 1..b_open + b_close];
                for part in inside.split(',') {
                    let clean = part.trim().trim_matches('"');
                    if !clean.is_empty() {
                        out.push(clean.to_string());
                    }
                }
            }
        }
    }
    out
}

/// Scans local network for Bitmon nodes via UDP broadcast and multicast
pub fn scan_lan(timeout: Duration) -> Vec<DiscoveredDevice> {
    let socket = match UdpSocket::bind("0.0.0.0:0") {
        Ok(s) => s,
        Err(_) => return Vec::new(),
    };

    socket.set_broadcast(true).ok();
    socket.set_read_timeout(Some(timeout)).ok();

    let discover_msg = r#"{"type":"DISCOVER","node_id":"BitmonWindowsDesktop"}"#;
    let local_ip = crate::http_server::get_local_lan_ip();
    let mut targets = vec![
        format!("255.255.255.255:{}", DISCOVERY_PORT),
        format!("{}:{}", MULTICAST_IPV4, DISCOVERY_PORT),
    ];
    let ip_parts: Vec<&str> = local_ip.split('.').collect();
    if ip_parts.len() == 4 {
        targets.push(format!("{}.{}.{}.255:{}", ip_parts[0], ip_parts[1], ip_parts[2], DISCOVERY_PORT));
    }

    for target in &targets {
        if let Ok(addr) = target.parse::<SocketAddr>() {
            let _ = socket.send_to(discover_msg.as_bytes(), addr);
        }
    }

    let mut devices: Vec<DiscoveredDevice> = Vec::new();
    let mut buf = [0u8; 2048];
    let start = std::time::Instant::now();

    while start.elapsed() < timeout {
        if let Ok((len, remote_addr)) = socket.recv_from(&mut buf) {
            let text = String::from_utf8_lossy(&buf[..len]);
            if let Some(m_type) = extract_string_field(&text, "type") {
                if m_type == "ANNOUNCE" || m_type == "FOUND" {
                    let node_id = extract_string_field(&text, "node_id")
                        .unwrap_or("Dispositivo Bitmon")
                        .to_string();
                    let http_port = extract_number_field(&text, "http_port").unwrap_or(8081) as u16;
                    let bitmons = extract_bitmons_array(&text);
                    let b64 = extract_string_field(&text, "b64").map(|s| s.to_string());
                    let ip = remote_addr.ip().to_string();

                    // Ignora 127.0.0.1 para não duplicar o próprio PC
                    if ip == "127.0.0.1" {
                        continue;
                    }

                    let display_node_id = if ip == local_ip {
                        format!("{} (Este PC)", node_id)
                    } else {
                        node_id
                    };

                    // Avoid duplicates
                    if !devices.iter().any(|d| d.address == ip && d.node_id == display_node_id) {
                        devices.push(DiscoveredDevice {
                            node_id: display_node_id,
                            address: ip,
                            http_port,
                            bitmons,
                            b64,
                        });
                    }
                }
            }
        } else {
            break;
        }
    }

    devices
}

/// Realiza o transporte/checkout de uma criatura de um dispositivo remoto (Android ou PC)
pub fn checkout_device(device: &DiscoveredDevice) -> Result<crate::bitmon::Bitmon, String> {
    // 1. Tenta Checkout via UDP na porta 9999 (funciona com o app Android e outros nós Bitmon)
    let socket = UdpSocket::bind("0.0.0.0:0").map_err(|e| e.to_string())?;
    socket.set_read_timeout(Some(Duration::from_millis(1500))).ok();
    let target_addr = format!("{}:{}", device.address, DISCOVERY_PORT);

    let checkout_msg = r#"{"type":"CHECKOUT"}"#;
    let _ = socket.send_to(checkout_msg.as_bytes(), &target_addr);

    // Se já recebemos o payload b64 no ANNOUNCE, decodificamos imediatamente após avisar o dispositivo
    if let Some(b64) = &device.b64 {
        if let Ok(raw) = crate::relay::base64_decode(b64) {
            if raw.len() >= crate::bitmon::PACKET_SIZE {
                if let Ok(mut pet) = crate::bitmon::Bitmon::decode(&raw[..crate::bitmon::PACKET_SIZE]) {
                    pet.health = crate::bitmon::HEALTH_NORMAL;
                    return Ok(pet);
                }
            }
        }
    }

    // Aguarda resposta UDP CHECKOUT_OK
    let mut buf = [0u8; 2048];
    if let Ok((len, _)) = socket.recv_from(&mut buf) {
        let text = String::from_utf8_lossy(&buf[..len]);
        if let Some(b64) = extract_string_field(&text, "b64") {
            if let Ok(raw) = crate::relay::base64_decode(b64) {
                if raw.len() >= crate::bitmon::PACKET_SIZE {
                    if let Ok(mut pet) = crate::bitmon::Bitmon::decode(&raw[..crate::bitmon::PACKET_SIZE]) {
                        pet.health = crate::bitmon::HEALTH_NORMAL;
                        return Ok(pet);
                    }
                }
            }
        }
    }

    // 2. Se falhar no UDP, tenta checkout HTTP caso o nó seja um PC rodando servidor HTTP
    if let Ok(mut stream) = std::net::TcpStream::connect_timeout(
        &format!("{}:{}", device.address, device.http_port).parse().unwrap_or("127.0.0.1:8081".parse().unwrap()),
        Duration::from_millis(1500),
    ) {
        use std::io::{Read, Write};
        let req = format!("POST /api/raw?action=checkout HTTP/1.1\r\nHost: {}\r\nContent-Length: 0\r\nConnection: close\r\n\r\n", device.address);
        let _ = stream.write_all(req.as_bytes());
        let mut resp = Vec::new();
        let _ = stream.read_to_end(&mut resp);
        if let Some(idx) = resp.windows(4).position(|w| w == b"\r\n\r\n") {
            let body = &resp[idx + 4..];
            if body.len() >= crate::bitmon::PACKET_SIZE {
                if let Ok(mut pet) = crate::bitmon::Bitmon::decode(&body[..crate::bitmon::PACKET_SIZE]) {
                    pet.health = crate::bitmon::HEALTH_NORMAL;
                    return Ok(pet);
                }
            }
        }
    }

    Err("Não foi possível transferir o Bitmon do dispositivo selecionado.".to_string())
}

/// Envia uma criatura para um dispositivo remoto (Android via UDP ou PC via HTTP)
pub fn send_device(device: &DiscoveredDevice, pet: &crate::bitmon::Bitmon) -> Result<(), String> {
    let mut traveler = pet.clone();
    traveler.health = crate::bitmon::HEALTH_NORMAL;
    traveler.generation = traveler.generation.wrapping_add(1);
    let packet = traveler.encode();
    let b64 = crate::relay::base64_encode(&packet);

    // 1. Tenta envio direto via UDP na porta 9999 (compatível com Android Beacon e nós Bitmon UDP)
    if let Ok(socket) = UdpSocket::bind("0.0.0.0:0") {
        socket.set_read_timeout(Some(Duration::from_millis(1500))).ok();
        let target_addr = format!("{}:{}", device.address, DISCOVERY_PORT);
        let send_msg = format!("{{\"type\":\"SEND\",\"name\":\"{}\",\"b64\":\"{}\"}}", traveler.name, b64);
        let _ = socket.send_to(send_msg.as_bytes(), &target_addr);

        let mut buf = [0u8; 2048];
        let start = std::time::Instant::now();
        while start.elapsed() < Duration::from_millis(1500) {
            if let Ok((len, _)) = socket.recv_from(&mut buf) {
                let text = String::from_utf8_lossy(&buf[..len]);
                if text.contains("SEND_OK") {
                    return Ok(());
                }
            } else {
                break;
            }
        }
    }

    // 2. Se não respondeu ao UDP SEND_OK, tenta envio via HTTP (porta 8081 de outro PC)
    let http_url = format!("{}:{}", device.address, device.http_port);
    if let Ok(addr) = http_url.parse::<SocketAddr>() {
        if let Ok(mut stream) = std::net::TcpStream::connect_timeout(&addr, Duration::from_millis(2000)) {
            use std::io::{Read, Write};
            let req = format!(
                "POST /api/raw HTTP/1.1\r\nHost: {}\r\nContent-Type: application/octet-stream\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
                device.address, packet.len()
            );
            if stream.write_all(req.as_bytes()).is_ok() && stream.write_all(&packet).is_ok() {
                let mut resp = Vec::new();
                let _ = stream.read_to_end(&mut resp);
                let resp_str = String::from_utf8_lossy(&resp);
                if resp_str.starts_with("HTTP/1.1 200") || resp_str.starts_with("HTTP/1.0 200") {
                    return Ok(());
                }
            }
        }
    }

    Err("O dispositivo não confirmou o recebimento da criatura pela rede local.".to_string())
}

/// Spawns background beacon thread to respond to Android queries
pub fn start_beacon(running: Arc<AtomicBool>, get_bitmons: impl Fn() -> Vec<String> + Send + 'static) {
    thread::spawn(move || {
        let socket = match UdpSocket::bind(format!("0.0.0.0:{}", DISCOVERY_PORT)) {
            Ok(s) => s,
            Err(_) => return, // Port already bound (e.g. by Go server), ignore
        };

        let mcast_ip: Ipv4Addr = match MULTICAST_IPV4.parse() {
            Ok(ip) => ip,
            Err(_) => return,
        };
        socket.join_multicast_v4(&mcast_ip, &Ipv4Addr::UNSPECIFIED).ok();
        socket.set_read_timeout(Some(Duration::from_millis(500))).ok();

        let mut buf = [0u8; 2048];
        while running.load(Ordering::Relaxed) {
            if let Ok((len, remote_addr)) = socket.recv_from(&mut buf) {
                let text = String::from_utf8_lossy(&buf[..len]);
                if let Some(m_type) = extract_string_field(&text, "type") {
                    if m_type == "DISCOVER" {
                        let bitmons = get_bitmons();
                        let b_list = bitmons.iter().map(|b| format!("\"{}\"", b)).collect::<Vec<_>>().join(",");
                        let resp = format!(
                            "{{\"type\":\"ANNOUNCE\",\"node_id\":\"PC Windows (Desktop)\",\"http_port\":8081,\"bitmons\":[{}]}}",
                            b_list
                        );
                        let _ = socket.send_to(resp.as_bytes(), remote_addr);
                    }
                }
            }
        }
    });
}
