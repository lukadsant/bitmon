use std::fs;
use std::io::{Read, Write};
use std::path::Path;
use std::time::{SystemTime, UNIX_EPOCH};

pub const PACKET_SIZE: usize = 64;
pub const MAGIC: [u8; 2] = [b'B', b'M'];
pub const VERSION: u8 = 1;

pub const HEALTH_NORMAL: u8 = 0;
pub const HEALTH_SLEEPING: u8 = 1;
pub const HEALTH_SICK: u8 = 2;
pub const HEALTH_IN_TRANSIT: u8 = 3;

#[derive(Debug, Clone)]
pub struct Bitmon {
    pub species_id: u8,
    pub name: String,
    pub xp: u32,
    pub level: u8,
    pub hunger: u8,
    pub energy: u8,
    pub happiness: u8,
    pub health: u8,
    pub branch_id: u8,
    pub generation: u32,
    pub birth_timestamp: u64,
    pub last_care_timestamp: u64,
    pub genesis_dna: [u8; 10],
    pub checksum: u32,
}

impl Bitmon {
    pub fn is_in_transit(&self) -> bool {
        self.health == HEALTH_IN_TRANSIT
    }

    pub fn new_default(name: &str) -> Self {
        let now = SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0);
        let mut dna = [0u8; 10];
        dna[0] = 1;
        dna[1] = 2;
        let mut b = Bitmon {
            species_id: 1, // CyberLizard
            name: name.to_string(),
            xp: 0,
            level: 5,
            hunger: 20,
            energy: 80,
            happiness: 90,
            health: 0,
            branch_id: 0,
            generation: 1,
            birth_timestamp: now,
            last_care_timestamp: now,
            genesis_dna: dna,
            checksum: 0,
        };
        b.checksum = b.calculate_crc32();
        b
    }

    pub fn load_from_file<P: AsRef<Path>>(path: P) -> Result<Self, String> {
        let bytes = fs::read(path).map_err(|e| format!("Erro ao ler arquivo: {}", e))?;
        Self::decode(&bytes)
    }

    pub fn save_to_file<P: AsRef<Path>>(&self, path: P) -> Result<(), String> {
        let bytes = self.encode();
        fs::write(path, bytes).map_err(|e| format!("Erro ao salvar arquivo: {}", e))
    }

    pub fn calculate_crc32(&self) -> u32 {
        let mut buf = [0u8; 60];
        buf[0] = MAGIC[0];
        buf[1] = MAGIC[1];
        buf[2] = VERSION;
        buf[3] = self.species_id;

        let name_bytes = self.name.as_bytes();
        let copy_len = name_bytes.len().min(16);
        buf[4..4 + copy_len].copy_from_slice(&name_bytes[..copy_len]);

        buf[20..24].copy_from_slice(&self.xp.to_be_bytes());
        buf[24] = self.level;
        buf[25] = self.hunger;
        buf[26] = self.energy;
        buf[27] = self.happiness;
        buf[28] = self.health;
        buf[29] = self.branch_id;
        buf[30..34].copy_from_slice(&self.generation.to_be_bytes());
        buf[34..42].copy_from_slice(&self.birth_timestamp.to_be_bytes());
        buf[42..50].copy_from_slice(&self.last_care_timestamp.to_be_bytes());
        buf[50..60].copy_from_slice(&self.genesis_dna);

        crc32_ieee(&buf)
    }

    pub fn encode(&self) -> [u8; PACKET_SIZE] {
        let mut buf = [0u8; PACKET_SIZE];
        buf[0] = MAGIC[0];
        buf[1] = MAGIC[1];
        buf[2] = VERSION;
        buf[3] = self.species_id;

        let name_bytes = self.name.as_bytes();
        let copy_len = name_bytes.len().min(16);
        buf[4..4 + copy_len].copy_from_slice(&name_bytes[..copy_len]);

        buf[20..24].copy_from_slice(&self.xp.to_be_bytes());
        buf[24] = self.level;
        buf[25] = self.hunger;
        buf[26] = self.energy;
        buf[27] = self.happiness;
        buf[28] = self.health;
        buf[29] = self.branch_id;
        buf[30..34].copy_from_slice(&self.generation.to_be_bytes());
        buf[34..42].copy_from_slice(&self.birth_timestamp.to_be_bytes());
        buf[42..50].copy_from_slice(&self.last_care_timestamp.to_be_bytes());
        buf[50..60].copy_from_slice(&self.genesis_dna);

        let crc = crc32_ieee(&buf[0..60]);
        buf[60..64].copy_from_slice(&crc.to_be_bytes());
        buf
    }

    pub fn decode(bytes: &[u8]) -> Result<Self, String> {
        if bytes.len() != PACKET_SIZE {
            return Err(format!("Tamanho inválido: esperado 64 bytes, obtido {}", bytes.len()));
        }
        if bytes[0] != MAGIC[0] || bytes[1] != MAGIC[1] {
            return Err("Magic bytes inválidos (esperado 'BM')".to_string());
        }
        if bytes[2] != VERSION {
            return Err(format!("Versão não suportada: {}", bytes[2]));
        }

        let expected_crc = u32::from_be_bytes([bytes[60], bytes[61], bytes[62], bytes[63]]);
        let actual_crc = crc32_ieee(&bytes[0..60]);
        if expected_crc != actual_crc {
            return Err(format!("CRC32 divergente: esperado 0x{:08X}, calculado 0x{:08X}", expected_crc, actual_crc));
        }

        let mut name_raw = &bytes[4..20];
        if let Some(pos) = name_raw.iter().position(|&b| b == 0) {
            name_raw = &name_raw[..pos];
        }
        let name = String::from_utf8_lossy(name_raw).trim().to_string();

        let xp = u32::from_be_bytes([bytes[20], bytes[21], bytes[22], bytes[23]]);
        let level = bytes[24];
        let hunger = bytes[25];
        let energy = bytes[26];
        let happiness = bytes[27];
        let health = bytes[28];
        let branch_id = bytes[29];
        let generation = u32::from_be_bytes([bytes[30], bytes[31], bytes[32], bytes[33]]);
        let birth_timestamp = u64::from_be_bytes([
            bytes[34], bytes[35], bytes[36], bytes[37], bytes[38], bytes[39], bytes[40], bytes[41]
        ]);
        let last_care_timestamp = u64::from_be_bytes([
            bytes[42], bytes[43], bytes[44], bytes[45], bytes[46], bytes[47], bytes[48], bytes[49]
        ]);

        let mut genesis_dna = [0u8; 10];
        genesis_dna.copy_from_slice(&bytes[50..60]);

        Ok(Bitmon {
            species_id: bytes[3],
            name,
            xp,
            level,
            hunger,
            energy,
            happiness,
            health,
            branch_id,
            generation,
            birth_timestamp,
            last_care_timestamp,
            genesis_dna,
            checksum: actual_crc,
        })
    }

    pub fn feed(&mut self, amount: u8) -> bool {
        let had_hunger = self.hunger > 0;
        self.hunger = self.hunger.saturating_sub(amount);
        self.happiness = (self.happiness + 5).min(100);
        self.xp += 10;
        self.generation += 1;
        self.last_care_timestamp = SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0);
        let new_level = 1 + (self.xp / 100);
        if new_level as u8 > self.level {
            self.level = (new_level as u8).min(100);
        }
        self.checksum = self.calculate_crc32();
        had_hunger || self.happiness < 100
    }

    pub fn play(&mut self) -> (bool, bool) {
        if self.energy < 10 {
            return (false, false);
        }
        self.energy = self.energy.saturating_sub(10);
        self.happiness = (self.happiness + 15).min(100);
        self.xp += 25;
        self.generation += 1;
        self.last_care_timestamp = SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0);

        let mut level_up = false;
        let new_level = 1 + (self.xp / 100);
        if new_level as u8 > self.level {
            self.level = (new_level as u8).min(100);
            level_up = true;
        }
        self.checksum = self.calculate_crc32();
        (true, level_up)
    }

    pub fn rest(&mut self, amount: u8) {
        self.energy = (self.energy + amount).min(100);
        self.generation += 1;
        self.last_care_timestamp = SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0);
        self.checksum = self.calculate_crc32();
    }

    pub fn pet(&mut self) {
        self.happiness = (self.happiness + 5).min(100);
        self.last_care_timestamp = SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0);
        self.checksum = self.calculate_crc32();
    }

    pub fn mitosis(&self) -> Self {
        let mut clone = self.clone();
        clone.branch_id = clone.branch_id.wrapping_add(1);
        clone.generation = clone.generation.wrapping_add(1);
        let base_name: String = self.name.chars().take(11).collect();
        clone.name = format!("{}-b{}", base_name.trim(), clone.branch_id);
        clone.checksum = clone.calculate_crc32();
        clone
    }
}

#[allow(dead_code)]
pub fn load_file<P: AsRef<Path>>(path: P) -> Result<Bitmon, String> {
    let mut file = fs::File::open(path).map_err(|e| format!("Erro ao abrir arquivo: {}", e))?;
    let mut buf = [0u8; PACKET_SIZE];
    file.read_exact(&mut buf).map_err(|e| format!("Erro ao ler 64 bytes: {}", e))?;
    Bitmon::decode(&buf)
}

#[allow(dead_code)]
pub fn save_file<P: AsRef<Path>>(path: P, pet: &Bitmon) -> Result<(), String> {
    let bytes = pet.encode();
    let mut file = fs::File::create(path).map_err(|e| format!("Erro ao criar arquivo: {}", e))?;
    file.write_all(&bytes).map_err(|e| format!("Erro ao escrever: {}", e))?;
    Ok(())
}

fn crc32_ieee(data: &[u8]) -> u32 {
    let mut crc = 0xFFFFFFFFu32;
    for &byte in data {
        crc ^= byte as u32;
        for _ in 0..8 {
            if (crc & 1) != 0 {
                crc = (crc >> 1) ^ 0xEDB88320;
            } else {
                crc >>= 1;
            }
        }
    }
    !crc
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_encode_decode_crc() {
        let pet = Bitmon::new_default("Faísca");
        let bytes = pet.encode();
        assert_eq!(bytes.len(), 64);
        assert_eq!(&bytes[0..2], b"BM");

        let decoded = Bitmon::decode(&bytes).expect("Falha ao decodificar");
        assert_eq!(decoded.name, "Faísca");
        assert_eq!(decoded.level, 5);
        assert_eq!(decoded.checksum, pet.checksum);
    }
}
