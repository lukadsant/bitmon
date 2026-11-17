#!/usr/bin/env python3
"""
Exemplo de Gerador de Bitmon Independente em Python puro (sem bibliotecas externas).
Demonstra a universalidade do protocolo aberto de 64 bytes.
"""

import struct
import time
import os
import zlib

MAGIC = b"BM"
PROTOCOL_VERSION = 1
SPECIES_SOLAR_BIRD = 5

def create_bitmon(name: str, species_id: int = SPECIES_SOLAR_BIRD) -> bytes:
    name_bytes = name.encode('utf-8')[:16].ljust(16, b'\x00')
    xp = 150
    level = 2
    hunger = 10
    energy = 95
    happiness = 90
    health = 0  # Normal
    branch_id = 0
    generation = 1
    birth_time = int(time.time())
    last_care_time = birth_time
    genesis_dna = os.urandom(10)

    # Empacota os primeiros 60 bytes em Big-Endian ('>')
    # 2s (Magic) + B (Version) + B (Species) + 16s (Name) + I (XP) + B (Level)
    # + B (Hunger) + B (Energy) + B (Happiness) + B (Health) + B (Branch)
    # + I (Gen) + Q (Birth) + Q (LastCare) + 10s (DNA)
    payload_format = ">2sBB16sIBBBBBBIIQQ10s"
    
    # Nota: Generation é uint32 (I), Birth e LastCare são uint64 (Q)
    packed_60 = struct.pack(
        ">2sBB16sIBBBBBBIQQ10s",
        MAGIC,
        PROTOCOL_VERSION,
        species_id,
        name_bytes,
        xp,
        level,
        hunger,
        energy,
        happiness,
        health,
        branch_id,
        generation,
        birth_time,
        last_care_time,
        genesis_dna
    )

    # Calcula CRC32 IEEE sobre os 60 bytes
    crc = zlib.crc32(packed_60) & 0xffffffff
    packed_crc = struct.pack(">I", crc)

    return packed_60 + packed_crc

if __name__ == "__main__":
    out_file = "solaris_from_python.bitmon"
    data = create_bitmon("Solaris", SPECIES_SOLAR_BIRD)
    with open(out_file, "wb") as f:
        f.write(data)
    print(f"✨ [Python Generator] Gerado '{out_file}' com exatamente {len(data)} bytes!")
