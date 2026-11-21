package org.bitmon.network

import android.content.Context
import android.net.wifi.WifiManager
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.bitmon.core.DiscoveredNode
import org.bitmon.core.DiscoveryParser
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.net.SocketTimeoutException

class LanDiscoveryManager(private val context: Context) {

    companion object {
        const val DISCOVERY_PORT = 9999
        const val MULTICAST_IPV4 = "239.255.42.99"
    }

    private val wifiManager = context.applicationContext.getSystemService(Context.WIFI_SERVICE) as? WifiManager

    private fun broadcastPacket(socket: DatagramSocket, data: ByteArray, port: Int) {
        // 1. Broadcast global IPv4 (255.255.255.255)
        try {
            val globalBcast = InetAddress.getByName("255.255.255.255")
            socket.send(DatagramPacket(data, data.size, globalBcast, port))
        } catch (_: Exception) {}

        // 2. Multicast IPv4 (239.255.42.99 - contorna bloqueios de AP Isolation)
        try {
            val mcastAddr = InetAddress.getByName(MULTICAST_IPV4)
            socket.send(DatagramPacket(data, data.size, mcastAddr, port))
        } catch (_: Exception) {}

        // 3. Broadcasts direcionados por interface de rede
        try {
            val interfaces = java.net.NetworkInterface.getNetworkInterfaces()
            while (interfaces.hasMoreElements()) {
                val iface = interfaces.nextElement()
                if (iface.isLoopback || !iface.isUp) continue
                for (addr in iface.interfaceAddresses) {
                    val bcast = addr.broadcast
                    if (bcast != null) {
                        try {
                            socket.send(DatagramPacket(data, data.size, bcast, port))
                        } catch (_: Exception) {}
                    }
                }
            }
        } catch (_: Exception) {}
    }

    /**
     * Scans the local network for Bitmon nodes broadcasting on port 9999.
     */
    suspend fun scan(
        timeoutMs: Long = 2000,
        onNodeFound: (DiscoveredNode) -> Unit
    ) = withContext(Dispatchers.IO) {
        val lock = wifiManager?.createMulticastLock("bitmon_discovery")
        lock?.setReferenceCounted(true)
        lock?.acquire()

        var socket: DatagramSocket? = null
        try {
            socket = DatagramSocket()
            socket.broadcast = true
            socket.soTimeout = 300 // Non-blocking poll interval

            val request = """{"type":"DISCOVER"}""".toByteArray(Charsets.UTF_8)
            broadcastPacket(socket, request, DISCOVERY_PORT)

            val startTime = System.currentTimeMillis()
            val buf = ByteArray(2048)
            val seenKeys = mutableSetOf<String>()

            while (System.currentTimeMillis() - startTime < timeoutMs) {
                val recvPacket = DatagramPacket(buf, buf.size)
                try {
                    socket.receive(recvPacket)
                    val json = String(recvPacket.data, 0, recvPacket.length, Charsets.UTF_8)
                    val ip = recvPacket.address.hostAddress ?: "unknown"
                    val node = DiscoveryParser.parse(json, ip)

                    if (node != null && node.type == "ANNOUNCE") {
                        val key = "${node.ip}:${node.httpPort}"
                        if (seenKeys.add(key)) {
                            withContext(Dispatchers.Main) {
                                onNodeFound(node)
                            }
                        }
                    }
                } catch (_: SocketTimeoutException) {
                    // Check time deadline and continue listening
                }
            }
        } finally {
            socket?.close()
            if (lock != null && lock.isHeld) {
                lock.release()
            }
        }
    }

    /**
     * Sends a targeted WHO_HAS query across the LAN to locate which host has a specific creature.
     */
    suspend fun locate(
        targetNameOrId: String,
        timeoutMs: Long = 2500,
        onFound: (DiscoveredNode) -> Unit
    ) = withContext(Dispatchers.IO) {
        val lock = wifiManager?.createMulticastLock("bitmon_locate")
        lock?.setReferenceCounted(true)
        lock?.acquire()

        var socket: DatagramSocket? = null
        try {
            socket = DatagramSocket()
            socket.broadcast = true
            socket.soTimeout = 400

            val request = """{"type":"WHO_HAS","target":"$targetNameOrId"}""".toByteArray(Charsets.UTF_8)
            broadcastPacket(socket, request, DISCOVERY_PORT)

            val startTime = System.currentTimeMillis()
            val buf = ByteArray(2048)

            while (System.currentTimeMillis() - startTime < timeoutMs) {
                val recvPacket = DatagramPacket(buf, buf.size)
                try {
                    socket.receive(recvPacket)
                    val json = String(recvPacket.data, 0, recvPacket.length, Charsets.UTF_8)
                    val ip = recvPacket.address.hostAddress ?: "unknown"
                    val node = DiscoveryParser.parse(json, ip)

                    if (node != null && node.type == "FOUND") {
                        withContext(Dispatchers.Main) {
                            onFound(node)
                        }
                        return@withContext
                    }
                } catch (_: SocketTimeoutException) {
                    // Timeout slice
                }
            }
        } finally {
            socket?.close()
            if (lock != null && lock.isHeld) {
                lock.release()
            }
        }
    }
}
