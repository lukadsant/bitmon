// Embedded HTTP Server for Bitmon Desktop (Port 8081)
// Receives Bitmon transport actions (checkin, checkout, raw binary) and serves APK download over local Wi-Fi / LAN.

use crate::bitmon::{Bitmon, HEALTH_IN_TRANSIT, HEALTH_NORMAL, PACKET_SIZE};
use crate::WM_BITMON_CHECKIN;
use std::io::{Read, Write};
use std::net::{TcpListener, TcpStream, UdpSocket};
use std::path::PathBuf;
use std::thread;
use windows_sys::Win32::Foundation::HWND;
use windows_sys::Win32::UI::WindowsAndMessaging::PostMessageW;

pub fn get_local_lan_ip() -> String {
    if let Ok(socket) = UdpSocket::bind("0.0.0.0:0") {
        if socket.connect("8.8.8.8:80").is_ok() {
            if let Ok(addr) = socket.local_addr() {
                let ip = addr.ip().to_string();
                if ip != "0.0.0.0" && !ip.starts_with("127.") {
                    return ip;
                }
            }
        }
    }
    "127.0.0.1".to_string()
}

pub fn find_apk_data() -> Option<Vec<u8>> {
    // 0. Variável de ambiente opcional
    if let Ok(env_path) = std::env::var("BITMON_APK_PATH") {
        if !env_path.is_empty() {
            if let Ok(data) = std::fs::read(env_path) {
                return Some(data);
            }
        }
    }
    // 1. Diretório corrente
    if let Ok(data) = std::fs::read("bitmon.apk") {
        return Some(data);
    }
    // 2. Próximo ao executável
    if let Ok(exe) = std::env::current_exe() {
        if let Some(parent) = exe.parent() {
            if let Ok(data) = std::fs::read(parent.join("bitmon.apk")) {
                return Some(data);
            }
        }
    }
    // 3. Pasta Downloads no Windows
    if let Ok(profile) = std::env::var("USERPROFILE") {
        let p = PathBuf::from(profile).join("Downloads").join("bitmon.apk");
        if let Ok(data) = std::fs::read(p) {
            return Some(data);
        }
    }
    // 4. Pasta Downloads no Linux/macOS/WSL
    if let Ok(home) = std::env::var("HOME") {
        let p = PathBuf::from(home).join("Downloads").join("bitmon.apk");
        if let Ok(data) = std::fs::read(p) {
            return Some(data);
        }
    }
    None
}

pub fn start_server(hwnd: HWND, port: u16, bitmon_path: PathBuf) {
    let hwnd_raw = hwnd as usize;
    thread::spawn(move || {
        let addr = format!("0.0.0.0:{}", port);
        let listener = match TcpListener::bind(&addr) {
            Ok(l) => l,
            Err(e) => {
                eprintln!("[HTTP] Não foi possível iniciar servidor na porta {}: {}", port, e);
                return;
            }
        };

        for stream in listener.incoming() {
            if let Ok(stream) = stream {
                let p = bitmon_path.clone();
                thread::spawn(move || {
                    let hwnd = hwnd_raw as HWND;
                    handle_client(stream, hwnd, p);
                });
            }
        }
    });
}

fn handle_client(mut stream: TcpStream, hwnd: HWND, bitmon_path: PathBuf) {
    let mut buf = Vec::new();
    let mut temp = [0u8; 1024];

    let mut content_len = None;
    let mut header_end = None;

    // Loop de leitura para garantir que todo o cabeçalho e corpo HTTP foram recebidos
    loop {
        let n = match stream.read(&mut temp) {
            Ok(n) if n > 0 => n,
            _ => break,
        };
        buf.extend_from_slice(&temp[..n]);

        if header_end.is_none() {
            if let Some(pos) = buf.windows(4).position(|w| w == b"\r\n\r\n") {
                header_end = Some(pos + 4);
                let header_str = String::from_utf8_lossy(&buf[..pos]);
                for line in header_str.lines() {
                    let lower = line.to_ascii_lowercase();
                    if lower.starts_with("content-length:") {
                        if let Some(val) = line.split(':').nth(1) {
                            content_len = val.trim().parse::<usize>().ok();
                        }
                    }
                }
            }
        }

        if let (Some(h_end), Some(cl)) = (header_end, content_len) {
            if buf.len() >= h_end + cl {
                break;
            }
        } else if header_end.is_some() && content_len.is_none() {
            break;
        }

        if buf.len() > 65536 {
            break;
        }
    }

    if buf.is_empty() {
        return;
    }

    let req_str = String::from_utf8_lossy(&buf);
    let mut lines = req_str.lines();
    let first_line = lines.next().unwrap_or("");
    let parts: Vec<&str> = first_line.split_whitespace().collect();
    if parts.len() < 2 {
        return;
    }

    let method = parts[0];
    let uri = parts[1];

    // CORS preflight
    if method == "OPTIONS" {
        let resp = "HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nAccess-Control-Allow-Methods: GET, POST, OPTIONS\r\nAccess-Control-Allow-Headers: Content-Type\r\nContent-Length: 0\r\n\r\n";
        let _ = stream.write_all(resp.as_bytes());
        return;
    }

    // Download direto do APK Android: /bitmon.apk ou /apk
    if (uri.starts_with("/bitmon.apk") || uri.starts_with("/apk")) && method == "GET" {
        if let Some(data) = find_apk_data() {
            let header = format!(
                "HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nContent-Type: application/vnd.android.package-archive\r\nContent-Disposition: attachment; filename=\"bitmon.apk\"\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
                data.len()
            );
            let _ = stream.write_all(header.as_bytes());
            let _ = stream.write_all(&data);
            return;
        } else {
            let resp = "HTTP/1.1 404 Not Found\r\nContent-Type: text/plain\r\nContent-Length: 26\r\n\r\nArquivo bitmon.apk ausente\n";
            let _ = stream.write_all(resp.as_bytes());
            return;
        }
    }

    // Página amigável de instalação mobile: /download ou /install
    if (uri.starts_with("/download") || uri.starts_with("/install")) && method == "GET" {
        let html = r#"<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Instalar Bitmon Android</title>
<style>
body { font-family: system-ui, -apple-system, sans-serif; background: #f0fdf4; color: #1e293b; display: flex; align-items: center; justify-content: center; min-height: 100vh; margin: 0; padding: 20px; box-sizing: border-box; }
.card { background: white; padding: 36px 24px; border-radius: 24px; box-shadow: 0 10px 30px rgba(0,0,0,0.06); text-align: center; max-width: 400px; width: 100%; border: 1px solid #bbf7d0; }
.emoji { font-size: 64px; margin-bottom: 12px; }
h1 { font-size: 24px; color: #166534; margin: 0 0 8px; }
p { font-size: 14px; color: #64748b; margin: 0 0 24px; line-height: 1.5; }
.btn { display: block; background: #22c55e; color: white; padding: 14px 24px; border-radius: 12px; font-weight: bold; font-size: 16px; text-decoration: none; box-shadow: 0 4px 12px rgba(34,197,94,0.3); }
.footer { font-size: 12px; color: #94a3b8; margin-top: 24px; }
</style>
</head>
<body>
<div class="card">
  <div class="emoji">🐲📱</div>
  <h1>Bitmon Mobile</h1>
  <p>Instale o aplicativo Android para passear, cuidar e sincronizar seu Bitmon diretamente pelo Wi-Fi ou QR Code!</p>
  <a class="btn" href="/bitmon.apk" download>📲 Baixar APK (Android)</a>
  <div class="footer">Servidor Nativo Bitmon Desktop</div>
</div>
</body>
</html>"#;
        let header = format!(
            "HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nContent-Type: text/html; charset=utf-8\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
            html.len()
        );
        let _ = stream.write_all(header.as_bytes());
        let _ = stream.write_all(html.as_bytes());
        return;
    }

    // Rotas de transporte: /api/raw, /api/checkin e /api/checkout
    if uri.starts_with("/api/raw") || uri.starts_with("/api/checkin") || uri.starts_with("/api/checkout") {
        // Se for checkout (transporte do PC para o celular/outro cliente via rede)
        let is_checkout = uri.contains("action=checkout") || uri.starts_with("/api/checkout");
        if is_checkout && (method == "POST" || method == "GET") {
            if let Ok(mut pet) = Bitmon::load_from_file(&bitmon_path) {
                if pet.is_in_transit() {
                    let resp = "HTTP/1.1 409 Conflict\r\nAccess-Control-Allow-Origin: *\r\nContent-Length: 25\r\nConnection: close\r\n\r\nBitmon ja esta em viagem\n";
                    let _ = stream.write_all(resp.as_bytes());
                    return;
                }

                // Cria o Bitmon viajante com saúde normal e incrementa a geração
                let mut traveler = pet.clone();
                traveler.health = HEALTH_NORMAL;
                traveler.generation = traveler.generation.wrapping_add(1);

                // Marca o Bitmon local no PC como em trânsito e incrementa a geração
                pet.health = HEALTH_IN_TRANSIT;
                pet.generation = pet.generation.wrapping_add(1);
                let _ = pet.save_to_file(&bitmon_path);

                // Notifica a janela principal do Windows para atualizar Shimeji e Fazenda
                unsafe {
                    PostMessageW(hwnd, WM_BITMON_CHECKIN, 0, 0);
                }

                let packet = traveler.encode();
                let header = format!(
                    "HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nContent-Type: application/octet-stream\r\nContent-Length: {}\r\nConnection: close\r\n\r\n",
                    packet.len()
                );
                let _ = stream.write_all(header.as_bytes());
                let _ = stream.write_all(&packet);
                return;
            } else {
                let resp = "HTTP/1.1 404 Not Found\r\nAccess-Control-Allow-Origin: *\r\nContent-Length: 17\r\nConnection: close\r\n\r\nNo Bitmon found\n";
                let _ = stream.write_all(resp.as_bytes());
                return;
            }
        }

        if method == "POST" {
            // Localiza início do corpo HTTP
            let body_bytes = if let Some(idx) = header_end {
                if idx <= buf.len() {
                    &buf[idx..]
                } else {
                    &[]
                }
            } else {
                &[]
            };

            let mut decoded_pet = None;

            // 1. Tenta decodificar como 64 bytes binários puros
            if body_bytes.len() >= PACKET_SIZE {
                if let Ok(pet) = Bitmon::decode(&body_bytes[..PACKET_SIZE]) {
                    decoded_pet = Some(pet);
                }
            }

            // 2. Se falhar, tenta decodificar como Base64
            if decoded_pet.is_none() && !body_bytes.is_empty() {
                let body_str = String::from_utf8_lossy(body_bytes).trim().to_string();
                let clean_b64 = body_str.trim_start_matches("bitmon://").trim_start_matches("bitmon:").trim();
                if let Ok(raw) = crate::relay::base64_decode(clean_b64) {
                    if raw.len() >= PACKET_SIZE {
                        if let Ok(pet) = Bitmon::decode(&raw[..PACKET_SIZE]) {
                            decoded_pet = Some(pet);
                        }
                    }
                }
            }

            if let Some(mut pet) = decoded_pet {
                // Restaura a saúde para Normal ao chegar no PC
                pet.health = HEALTH_NORMAL;
                let _ = pet.save_to_file(&bitmon_path);

                // Notifica a janela principal do Windows para atualizar Shimeji e Fazenda
                unsafe {
                    PostMessageW(hwnd, WM_BITMON_CHECKIN, 0, 0);
                }

                let resp = "HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nContent-Type: text/plain\r\nContent-Length: 2\r\n\r\nOK";
                let _ = stream.write_all(resp.as_bytes());
                return;
            } else {
                let resp = "HTTP/1.1 400 Bad Request\r\nAccess-Control-Allow-Origin: *\r\nContent-Length: 24\r\n\r\nInvalid Bitmon payload\n";
                let _ = stream.write_all(resp.as_bytes());
                return;
            }
        } else if method == "GET" {
            if let Ok(pet) = Bitmon::load_from_file(&bitmon_path) {
                let packet = pet.encode();
                let header = format!(
                    "HTTP/1.1 200 OK\r\nAccess-Control-Allow-Origin: *\r\nContent-Type: application/octet-stream\r\nContent-Length: {}\r\n\r\n",
                    packet.len()
                );
                let _ = stream.write_all(header.as_bytes());
                let _ = stream.write_all(&packet);
                return;
            }
        }
    }

    // Resposta padrão 404
    let resp = "HTTP/1.1 404 Not Found\r\nContent-Length: 9\r\n\r\nNot Found";
    let _ = stream.write_all(resp.as_bytes());
}
