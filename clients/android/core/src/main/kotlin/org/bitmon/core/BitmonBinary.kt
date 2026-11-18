package org.bitmon.core

import java.nio.ByteBuffer
import java.nio.ByteOrder
import java.nio.charset.StandardCharsets
import java.util.zip.CRC32

object BitmonBinary {
    const val PACKET_SIZE = 64
    const val DATA_SIZE = 60

    fun calculateCRC32(bytes: ByteArray, offset: Int = 0, length: Int = bytes.size): Long {
        val crc = CRC32()
        crc.update(bytes, offset, length)
        return crc.value
    }

    fun unpack(bytes: ByteArray): Bitmon {
        require(bytes.size == PACKET_SIZE) {
            "Invalid Bitmon packet size: expected $PACKET_SIZE, got ${bytes.size}"
        }

        val buf = ByteBuffer.wrap(bytes).order(ByteOrder.BIG_ENDIAN)

        // Magic bytes
        val m0 = buf.get().toInt().toChar()
        val m1 = buf.get().toInt().toChar()
        val magic = "$m0$m1"
        require(magic == "BM") { "Invalid magic bytes: $magic" }

        val version = buf.get().toInt() and 0xFF
        val speciesId = buf.get().toInt() and 0xFF

        val nameBytes = ByteArray(16)
        buf.get(nameBytes)
        val rawName = String(nameBytes, StandardCharsets.UTF_8)
        val nullIdx = rawName.indexOf('\u0000')
        val name = if (nullIdx >= 0) rawName.substring(0, nullIdx) else rawName

        val xp = buf.getInt().toLong() and 0xFFFFFFFFL
        val level = buf.get().toInt() and 0xFF
        val hunger = buf.get().toInt() and 0xFF
        val energy = buf.get().toInt() and 0xFF
        val happiness = buf.get().toInt() and 0xFF
        val health = buf.get().toInt() and 0xFF
        val branchId = buf.get().toInt() and 0xFF
        val generation = buf.getInt().toLong() and 0xFFFFFFFFL
        val birthTime = buf.getLong()
        val lastCareTime = buf.getLong()

        val genesisDna = ByteArray(10)
        buf.get(genesisDna)

        val storedChecksum = buf.getInt().toLong() and 0xFFFFFFFFL
        val calculated = calculateCRC32(bytes, 0, DATA_SIZE)

        require(storedChecksum == calculated) {
            "Corrupt Bitmon: CRC32 mismatch (stored: 0x${java.lang.Long.toHexString(storedChecksum)}, calculated: 0x${java.lang.Long.toHexString(calculated)})"
        }

        return Bitmon(
            magic = magic,
            version = version,
            speciesId = speciesId,
            name = name,
            xp = xp,
            level = level,
            hunger = hunger,
            energy = energy,
            happiness = happiness,
            healthStatus = health,
            branchId = branchId,
            generation = generation,
            birthTimestamp = birthTime,
            lastCareTimestamp = lastCareTime,
            genesisDna = genesisDna,
            checksum = storedChecksum
        )
    }

    fun pack(b: Bitmon): ByteArray {
        val bytes = ByteArray(PACKET_SIZE)
        val buf = ByteBuffer.wrap(bytes).order(ByteOrder.BIG_ENDIAN)

        // 0..1 Magic
        buf.put(b.magic.getOrElse(0) { 'B' }.code.toByte())
        buf.put(b.magic.getOrElse(1) { 'M' }.code.toByte())

        // 2 Version
        buf.put(b.version.toByte())

        // 3 Species ID
        buf.put(b.speciesId.toByte())

        // 4..19 Name (16 bytes, null-padded)
        val nameBytes = ByteArray(16)
        val src = b.name.toByteArray(StandardCharsets.UTF_8)
        System.arraycopy(src, 0, nameBytes, 0, minOf(src.size, 16))
        buf.put(nameBytes)

        // 20..23 XP
        buf.putInt((b.xp and 0xFFFFFFFFL).toInt())

        // 24 Level
        buf.put(b.level.toByte())

        // 25 Hunger
        buf.put(b.hunger.toByte())

        // 26 Energy
        buf.put(b.energy.toByte())

        // 27 Happiness
        buf.put(b.happiness.toByte())

        // 28 Health
        buf.put(b.healthStatus.toByte())

        // 29 Branch ID
        buf.put(b.branchId.toByte())

        // 30..33 Generation
        buf.putInt((b.generation and 0xFFFFFFFFL).toInt())

        // 34..41 Birth timestamp
        buf.putLong(b.birthTimestamp)

        // 42..49 Last care timestamp
        buf.putLong(b.lastCareTimestamp)

        // 50..59 Genesis DNA (10 bytes)
        val dna = ByteArray(10)
        System.arraycopy(b.genesisDna, 0, dna, 0, minOf(b.genesisDna.size, 10))
        buf.put(dna)

        // 60..63 CRC32
        val crc = calculateCRC32(bytes, 0, DATA_SIZE)
        buf.putInt((crc and 0xFFFFFFFFL).toInt())

        return bytes
    }
}
