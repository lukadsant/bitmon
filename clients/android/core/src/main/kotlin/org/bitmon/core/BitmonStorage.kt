package org.bitmon.core

import java.io.File

object BitmonStorage {
    const val CARRIER_FILENAME = "carrier.bitmon"

    fun hasCarrier(dir: File): Boolean {
        val file = File(dir, CARRIER_FILENAME)
        return file.exists() && file.length() == BitmonBinary.PACKET_SIZE.toLong()
    }

    fun saveCarrier(dir: File, mon: Bitmon): Boolean {
        return try {
            if (!dir.exists()) dir.mkdirs()
            val file = File(dir, CARRIER_FILENAME)
            val bytes = BitmonBinary.pack(mon)
            file.writeBytes(bytes)
            true
        } catch (_: Exception) {
            false
        }
    }

    fun loadCarrier(dir: File): Bitmon? {
        val file = File(dir, CARRIER_FILENAME)
        if (!file.exists() || file.length() != BitmonBinary.PACKET_SIZE.toLong()) {
            return null
        }
        return try {
            val bytes = file.readBytes()
            BitmonBinary.unpack(bytes)
        } catch (_: Exception) {
            null
        }
    }

    fun clearCarrier(dir: File): Boolean {
        val file = File(dir, CARRIER_FILENAME)
        return if (file.exists()) {
            file.delete()
        } else {
            true
        }
    }
}
