package org.bitmon.network

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.bitmon.core.Bitmon
import org.bitmon.core.BitmonBinary
import java.io.ByteArrayOutputStream
import java.io.InputStream
import java.net.HttpURLConnection
import java.net.URL

object BitmonClient {

    /**
     * Downloads the 64-byte binary creature from the given node's portal REST API.
     */
    suspend fun fetchBitmon(ip: String, port: Int): Result<Bitmon> = withContext(Dispatchers.IO) {
        try {
            val url = URL("http://$ip:$port/api/raw")
            val conn = url.openConnection() as HttpURLConnection
            conn.connectTimeout = 3000
            conn.readTimeout = 3000
            conn.requestMethod = "GET"

            if (conn.responseCode != 200) {
                val errBody = readErrorSafely(conn)
                val msg = if (errBody.isNotEmpty()) "HTTP error ${conn.responseCode}: $errBody" else "HTTP error: ${conn.responseCode}"
                return@withContext Result.failure(Exception(msg))
            }

            val bytes = readBytesFully(conn.inputStream)
            if (bytes.size != BitmonBinary.PACKET_SIZE) {
                return@withContext Result.failure(Exception("Invalid packet size: expected 64, got ${bytes.size}"))
            }

            val bitmon = BitmonBinary.unpack(bytes)
            Result.success(bitmon)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }

    /**
     * Checks out the creature from the PC room (locks PC to InTransit) and brings
     * the active creature to this device.
     */
    suspend fun checkoutBitmon(ip: String, port: Int): Result<Bitmon> = withContext(Dispatchers.IO) {
        try {
            val url = URL("http://$ip:$port/api/raw?action=checkout")
            val conn = url.openConnection() as HttpURLConnection
            conn.connectTimeout = 3000
            conn.readTimeout = 3000
            conn.requestMethod = "POST"
            conn.setFixedLengthStreamingMode(0)

            if (conn.responseCode == 409) {
                return@withContext Result.failure(Exception("Bitmon já está ausente em outra sala!"))
            }
            if (conn.responseCode != 200) {
                val errBody = readErrorSafely(conn)
                val msg = if (errBody.isNotEmpty()) "HTTP checkout error ${conn.responseCode}: $errBody" else "HTTP checkout error: ${conn.responseCode}"
                return@withContext Result.failure(Exception(msg))
            }

            val bytes = readBytesFully(conn.inputStream)
            if (bytes.size != BitmonBinary.PACKET_SIZE) {
                return@withContext Result.failure(Exception("Invalid packet size: expected 64, got ${bytes.size}"))
            }

            val bitmon = BitmonBinary.unpack(bytes)
            Result.success(bitmon)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }

    /**
     * Sends an updated 64-byte Bitmon back to the node's portal (restoring HealthNormal on PC).
     */
    suspend fun sendBitmon(ip: String, port: Int, bitmon: Bitmon): Result<Unit> = withContext(Dispatchers.IO) {
        try {
            val url = URL("http://$ip:$port/api/raw")
            val conn = url.openConnection() as HttpURLConnection
            conn.connectTimeout = 3000
            conn.readTimeout = 3000
            conn.requestMethod = "POST"
            conn.doOutput = true
            conn.setRequestProperty("Content-Type", "application/octet-stream")

            val payload = BitmonBinary.pack(bitmon)
            conn.outputStream.use { os ->
                os.write(payload)
                os.flush()
            }

            if (conn.responseCode == 200) {
                Result.success(Unit)
            } else {
                val errBody = readErrorSafely(conn)
                val msg = if (errBody.isNotEmpty()) "HTTP checkin failed (${conn.responseCode}): $errBody" else "HTTP checkin failed: ${conn.responseCode}"
                Result.failure(Exception(msg))
            }
        } catch (e: Exception) {
            Result.failure(e)
        }
    }

    data class RelayDepositResult(
        val code: String,
        val cancelKey: String,
        val expiresInSec: Int,
        val petName: String,
        val level: Int
    )

    /**
     * Deposits creature to a public Bitmon Relay, returning a 6-digit trade code.
     */
    suspend fun depositToRelay(relayUrl: String, bitmon: Bitmon, ttlMin: Int = 10): Result<RelayDepositResult> = withContext(Dispatchers.IO) {
        try {
            val base = relayUrl.trimEnd('/')
            val url = URL("$base/api/relay/deposit?ttl=$ttlMin")
            val conn = url.openConnection() as HttpURLConnection
            conn.connectTimeout = 5000
            conn.readTimeout = 5000
            conn.requestMethod = "POST"
            conn.doOutput = true
            conn.setRequestProperty("Content-Type", "application/octet-stream")

            val payload = BitmonBinary.pack(bitmon)
            conn.outputStream.use { os ->
                os.write(payload)
                os.flush()
            }

            if (conn.responseCode != 201) {
                val errBody = readErrorSafely(conn)
                return@withContext Result.failure(Exception("Relay deposit failed (${conn.responseCode}): $errBody"))
            }

            val respText = conn.inputStream.bufferedReader().use { it.readText() }
            val json = org.json.JSONObject(respText)
            val result = RelayDepositResult(
                code = json.getString("code"),
                cancelKey = json.getString("cancel_key"),
                expiresInSec = json.optInt("expires_in_sec", 600),
                petName = json.optString("pet_name", bitmon.name),
                level = json.optInt("level", bitmon.level.toInt())
            )
            Result.success(result)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }

    /**
     * Claims a creature from a public Bitmon Relay using the 6-digit trade code.
     */
    suspend fun claimFromRelay(relayUrl: String, code: String): Result<Bitmon> = withContext(Dispatchers.IO) {
        try {
            val base = relayUrl.trimEnd('/')
            val cleanCode = code.replace("-", "").trim()
            val url = URL("$base/api/relay/claim?format=raw&code=$cleanCode")
            val conn = url.openConnection() as HttpURLConnection
            conn.connectTimeout = 5000
            conn.readTimeout = 5000
            conn.requestMethod = "POST"
            conn.setRequestProperty("Accept", "application/octet-stream")
            conn.setFixedLengthStreamingMode(0)

            if (conn.responseCode == 404) {
                return@withContext Result.failure(Exception("Código não encontrado, já resgatado ou expirado!"))
            }
            if (conn.responseCode != 200) {
                val errBody = readErrorSafely(conn)
                return@withContext Result.failure(Exception("Relay claim failed (${conn.responseCode}): $errBody"))
            }

            val bytes = readBytesFully(conn.inputStream)
            if (bytes.size != BitmonBinary.PACKET_SIZE) {
                return@withContext Result.failure(Exception("Invalid packet size: expected 64, got ${bytes.size}"))
            }

            val bitmon = BitmonBinary.unpack(bytes)
            Result.success(bitmon)
        } catch (e: Exception) {
            Result.failure(e)
        }
    }

    private fun readErrorSafely(conn: HttpURLConnection): String {
        return try {
            conn.errorStream?.bufferedReader()?.use { it.readText() }?.trim() ?: ""
        } catch (_: Exception) {
            ""
        }
    }

    private fun readBytesFully(inputStream: InputStream): ByteArray {
        val baos = ByteArrayOutputStream()
        val buffer = ByteArray(128)
        var read: Int
        inputStream.use { input ->
            while (input.read(buffer).also { read = it } != -1) {
                baos.write(buffer, 0, read)
            }
        }
        return baos.toByteArray()
    }
}
