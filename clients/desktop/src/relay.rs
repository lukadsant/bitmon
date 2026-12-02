// Bitmon Cloud Relay Native Client
// Communicates with Cloud Relay server over TCP socket (HTTP/1.1 REST) with zero dependencies.

use crate::bitmon::{Bitmon, PACKET_SIZE};
use std::io::{Read, Write};
use std::net::TcpStream;
use std::time::Duration;

pub const DEFAULT_RELAY_HOST: &str = "127.0.0.1";
pub const DEFAULT_RELAY_PORT: u16 = 9999;

pub fn normalize_code(code: &str) -> String {
    code.chars().filter(|c| c.is_ascii_digit()).collect()
}

pub fn base64_encode(data: &[u8]) -> String {
    const TABLE: &[u8] = b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";
    let mut out = String::with_capacity((data.len() + 2) / 3 * 4);
    for chunk in data.chunks(3) {
        let b0 = chunk[0];
        let b1 = if chunk.len() > 1 { chunk[1] } else { 0 };
        let b2 = if chunk.len() > 2 { chunk[2] } else { 0 };

        out.push(TABLE[(b0 >> 2) as usize] as char);
        out.push(TABLE[(((b0 & 0x03) << 4) | (b1 >> 4)) as usize] as char);
        if chunk.len() > 1 {
            out.push(TABLE[(((b1 & 0x0F) << 2) | (b2 >> 6)) as usize] as char);
        } else {
            out.push('=');
        }
        if chunk.len() > 2 {
            out.push(TABLE[(b2 & 0x3F) as usize] as char);
        } else {
            out.push('=');
        }
    }
    out
}

pub fn base64_decode(input: &str) -> Result<Vec<u8>, String> {
    fn decode_char(c: u8) -> Result<u8, String> {
        match c {
            b'A'..=b'Z' => Ok(c - b'A'),
            b'a'..=b'z' => Ok(c - b'a' + 26),
            b'0'..=b'9' => Ok(c - b'0' + 52),
            b'+' => Ok(62),
            b'/' => Ok(63),
            b'=' => Ok(0),
            _ => Err(format!("Caractere Base64 inválido: {}", c as char)),
        }
    }

    let clean: Vec<u8> = input.bytes().filter(|b| !b.is_ascii_whitespace()).collect();
    if clean.len() % 4 != 0 {
        return Err("Comprimento Base64 inválido".to_string());
    }

    let mut out = Vec::with_capacity(clean.len() / 4 * 3);
    for chunk in clean.chunks(4) {
        let c0 = decode_char(chunk[0])?;
        let c1 = decode_char(chunk[1])?;
        let c2 = decode_char(chunk[2])?;
        let c3 = decode_char(chunk[3])?;

        let b0 = (c0 << 2) | (c1 >> 4);
        out.push(b0);

        if chunk[2] != b'=' {
            let b1 = ((c1 & 0x0F) << 4) | (c2 >> 2);
            out.push(b1);
        }
        if chunk[3] != b'=' {
            let b2 = ((c2 & 0x03) << 6) | c3;
            out.push(b2);
        }
    }
    Ok(out)
}

fn extract_json_string<'a>(json: &'a str, key: &str) -> Option<&'a str> {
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

fn http_post(host: &str, port: u16, path: &str, json_body: &str) -> Result<String, String> {
    let addr = format!("{}:{}", host, port);
    let mut stream = TcpStream::connect_timeout(
        &addr.parse().map_err(|e| format!("Endereço inválido {}: {}", addr, e))?,
        Duration::from_secs(3),
    ).map_err(|e| format!("Não foi possível conectar ao Relay em {}: {}", addr, e))?;

    stream.set_read_timeout(Some(Duration::from_secs(4))).ok();
    stream.set_write_timeout(Some(Duration::from_secs(4))).ok();

    let request = format!(
        "POST {} HTTP/1.1\r\nHost: {}:{}\r\nContent-Type: application/json\r\nContent-Length: {}\r\nConnection: close\r\n\r\n{}",
        path, host, port, json_body.len(), json_body
    );

    stream.write_all(request.as_bytes()).map_err(|e| format!("Erro ao enviar requisição: {}", e))?;

    let mut response = String::new();
    stream.read_to_string(&mut response).map_err(|e| format!("Erro ao ler resposta do Relay: {}", e))?;

    let body_start = response.find("\r\n\r\n").map(|p| p + 4).unwrap_or(0);
    let body = &response[body_start..];

    if !response.starts_with("HTTP/1.1 200") && !response.starts_with("HTTP/1.0 200") {
        if let Some(err_msg) = extract_json_string(body, "error") {
            return Err(format!("Erro do Relay: {}", err_msg));
        }
        return Err(format!("Erro HTTP do Relay: {}", body));
    }

    Ok(body.to_string())
}

/// Deposita um Bitmon no Cloud Relay e retorna o código numérico de 6 dígitos
pub fn deposit(pet: &Bitmon, host: &str, port: u16) -> Result<String, String> {
    let bytes = pet.encode();
    let b64 = base64_encode(&bytes);
    let body = format!("{{\"b64\":\"{}\",\"ttl_min\":10}}", b64);

    let resp = http_post(host, port, "/api/relay/deposit", &body)?;
    if let Some(code) = extract_json_string(&resp, "code") {
        Ok(code.to_string())
    } else {
        Err(format!("Resposta do Relay não continha código: {}", resp))
    }
}

/// Resgata um Bitmon do Cloud Relay através do código de 6 dígitos
pub fn claim(code: &str, host: &str, port: u16) -> Result<Bitmon, String> {
    let clean_code = normalize_code(code);
    if clean_code.len() != 6 {
        return Err(format!("Código deve conter exatamente 6 dígitos (recebido: {})", clean_code));
    }

    let body = format!("{{\"code\":\"{}\"}}", clean_code);
    let resp = http_post(host, port, "/api/relay/claim", &body)?;

    if let Some(b64) = extract_json_string(&resp, "b64") {
        let bytes = base64_decode(b64)?;
        if bytes.len() != PACKET_SIZE {
            return Err(format!("Pacote inválido recebido do Relay: {} bytes", bytes.len()));
        }
        Bitmon::decode(&bytes)
    } else {
        Err(format!("Resposta do Relay não continha payload: {}", resp))
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_base64_roundtrip() {
        let data = b"BitmonProtocol64BytesPacketTestingPayload123456";
        let encoded = base64_encode(data);
        let decoded = base64_decode(&encoded).expect("Falha ao decodificar");
        assert_eq!(data.as_slice(), decoded.as_slice());
    }

    #[test]
    fn test_normalize_code() {
        assert_eq!(normalize_code(" 834-291 "), "834291");
        assert_eq!(normalize_code("12 34 56"), "123456");
    }

    #[test]
    fn test_extract_json_string() {
        let json = r#"{"code":"482190","cancel_key":"abc123xyz"}"#;
        assert_eq!(extract_json_string(json, "code"), Some("482190"));
        assert_eq!(extract_json_string(json, "cancel_key"), Some("abc123xyz"));
        assert_eq!(extract_json_string(json, "missing"), None);
    }
}
