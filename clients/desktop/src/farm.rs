// Local Farm Manager for Bitmon Desktop
// Scans, organizes, and manages up to 6 creatures in the local pasture (3x2 grid).

use crate::bitmon::Bitmon;
use std::fs;
use std::path::{Path, PathBuf};

pub const MAX_FARM_SLOTS: usize = 6;

#[derive(Debug, Clone)]
pub struct FarmSlot {
    pub pet: Bitmon,
    pub path: PathBuf,
}

#[derive(Debug)]
pub struct FarmState {
    pub slots: Vec<FarmSlot>,
    pub active_index: usize,
    pub base_dir: PathBuf,
}

impl FarmState {
    pub fn scan_dir<P: AsRef<Path>>(dir: P) -> Self {
        let base_dir = dir.as_ref().to_path_buf();
        let mut slots = Vec::new();

        if let Ok(entries) = fs::read_dir(&base_dir) {
            for entry in entries.flatten() {
                let path = entry.path();
                if path.is_file() {
                    let ext = path.extension().and_then(|e| e.to_str()).unwrap_or("");
                    if ext.eq_ignore_ascii_case("bitmon") {
                        if let Ok(pet) = Bitmon::load_from_file(&path) {
                            slots.push(FarmSlot { pet, path });
                            if slots.len() >= MAX_FARM_SLOTS {
                                break;
                            }
                        }
                    }
                }
            }
        }

        // If no creatures exist, create a default draco.bitmon
        if slots.is_empty() {
            let default_path = base_dir.join("draco.bitmon");
            let default_pet = Bitmon::new_default("Draco");
            let _ = default_pet.save_to_file(&default_path);
            slots.push(FarmSlot {
                pet: default_pet,
                path: default_path,
            });
        }

        FarmState {
            slots,
            active_index: 0,
            base_dir,
        }
    }

    pub fn active_slot(&self) -> &FarmSlot {
        &self.slots[self.active_index.min(self.slots.len().saturating_sub(1))]
    }

    #[allow(dead_code)]
    pub fn active_slot_mut(&mut self) -> &mut FarmSlot {
        let idx = self.active_index.min(self.slots.len().saturating_sub(1));
        &mut self.slots[idx]
    }

    pub fn set_active(&mut self, index: usize) -> bool {
        if index < self.slots.len() {
            self.active_index = index;
            true
        } else {
            false
        }
    }

    pub fn add_creature(&mut self, pet: Bitmon, target_filename: &str) -> Result<usize, String> {
        let safe_name = if target_filename.is_empty() {
            format!("{}.bitmon", pet.name.to_lowercase())
        } else if !target_filename.ends_with(".bitmon") {
            format!("{}.bitmon", target_filename)
        } else {
            target_filename.to_string()
        };

        let path = self.base_dir.join(safe_name);
        pet.save_to_file(&path)?;

        // If existing file with same path is already in slots, update it
        if let Some(pos) = self.slots.iter().position(|s| s.path == path) {
            self.slots[pos].pet = pet;
            return Ok(pos);
        }

        if self.slots.len() < MAX_FARM_SLOTS {
            self.slots.push(FarmSlot { pet, path });
            Ok(self.slots.len() - 1)
        } else {
            // Replace currently active or last slot
            let replace_idx = self.active_index;
            self.slots[replace_idx] = FarmSlot { pet, path };
            Ok(replace_idx)
        }
    }

    #[allow(dead_code)]
    pub fn refresh(&mut self) {
        let active_path = self.active_slot().path.clone();
        let scanned = Self::scan_dir(&self.base_dir);
        self.slots = scanned.slots;
        if let Some(pos) = self.slots.iter().position(|s| s.path == active_path) {
            self.active_index = pos;
        } else {
            self.active_index = 0;
        }
    }

    #[allow(dead_code)]
    pub fn save_active(&self) -> Result<(), String> {
        let slot = self.active_slot();
        slot.pet.save_to_file(&slot.path)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::env;

    #[test]
    fn test_farm_scan_and_default() {
        let tmp_dir = env::temp_dir().join("bitmon_test_farm_dir");
        let _ = fs::create_dir_all(&tmp_dir);

        let mut farm = FarmState::scan_dir(&tmp_dir);
        assert!(!farm.slots.is_empty());
        assert_eq!(farm.active_slot().pet.name, "Draco");

        // Add a second pet
        let mut sparky = Bitmon::new_default("Sparky");
        sparky.species_id = 2;
        let idx = farm.add_creature(sparky, "sparky.bitmon").expect("Falha ao adicionar");
        assert_eq!(farm.slots.len(), 2);
        assert!(farm.set_active(idx));
        assert_eq!(farm.active_slot().pet.name, "Sparky");

        let _ = fs::remove_dir_all(&tmp_dir);
    }
}
