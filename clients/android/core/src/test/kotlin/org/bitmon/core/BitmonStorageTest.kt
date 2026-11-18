package org.bitmon.core

import org.junit.jupiter.api.Test
import org.junit.jupiter.api.io.TempDir
import java.io.File
import kotlin.test.assertEquals
import kotlin.test.assertFalse
import kotlin.test.assertNotNull
import kotlin.test.assertNull
import kotlin.test.assertTrue

class BitmonStorageTest {

    private val dracoHex = "424d010a447261636f000000000000000000000000000e882600546400000000000f000000006afcace7000000006afcd85348517991895c2c5b5abe30320651"

    private fun hexToBytes(hex: String): ByteArray {
        val result = ByteArray(hex.length / 2)
        for (i in result.indices) {
            val index = i * 2
            result[i] = hex.substring(index, index + 2).toInt(16).toByte()
        }
        return result
    }

    @Test
    fun testSaveAndLoadCarrier(@TempDir tempDir: File) {
        assertFalse(BitmonStorage.hasCarrier(tempDir))
        assertNull(BitmonStorage.loadCarrier(tempDir))

        val mon = BitmonBinary.unpack(hexToBytes(dracoHex))
        val saved = BitmonStorage.saveCarrier(tempDir, mon)
        assertTrue(saved)
        assertTrue(BitmonStorage.hasCarrier(tempDir))

        val loaded = BitmonStorage.loadCarrier(tempDir)
        assertNotNull(loaded)
        assertEquals(mon.name, loaded.name)
        assertEquals(mon.xp, loaded.xp)
        assertEquals(mon.level, loaded.level)
        assertEquals(mon.checksum, loaded.checksum)

        // Clear carrier
        val cleared = BitmonStorage.clearCarrier(tempDir)
        assertTrue(cleared)
        assertFalse(BitmonStorage.hasCarrier(tempDir))
        assertNull(BitmonStorage.loadCarrier(tempDir))
    }
}
