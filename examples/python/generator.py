#!/usr/bin/env python3
"""
Standalone Bitmon Generator Example in pure Python (zero external dependencies).
Demonstrates the interoperability of the open 64-byte binary protocol.
"""

import os
import struct
import time
import zlib

MAGIC = b"BM"
PROTOCOL_VERSION = 1
SPECIES_SOLAR_BIRD = 5


def create_bitmon(name: str, species_id: int = SPECIES_SOLAR_BIRD) -> bytes:
    name_bytes = name.encode("utf-8")[:16].ljust(16, b"\x00")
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

    # Pack the first 60 bytes in Big-Endian ('>') network byte order:
    # 2s (Magic) + B (Version) + B (Species) + 16s (Name) + I (XP) + B (Level)
    # + B (Hunger) + B (Energy) + B (Happiness) + B (Health) + B (Branch)
    # + I (Generation) + Q (Birth) + Q (LastCare) + 10s (GenesisDNA)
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
        genesis_dna,
    )

    # Compute IEEE 802.3 CRC32 checksum over the first 60 bytes
    crc = zlib.crc32(packed_60) & 0xFFFFFFFF
    packed_crc = struct.pack(">I", crc)

    return packed_60 + packed_crc


if __name__ == "__main__":
    out_file = "solaris_from_python.bitmon"
    data = create_bitmon("Solaris", SPECIES_SOLAR_BIRD)
    with open(out_file, "wb") as f:
        f.write(data)
    print(f"✨ [Python Generator] Created '{out_file}' with exactly {len(data)} bytes!")
