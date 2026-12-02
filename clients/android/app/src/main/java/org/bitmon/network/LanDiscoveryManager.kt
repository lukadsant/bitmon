package org.bitmon.network

import android.content.Context
import android.net.wifi.WifiManager
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.bitmon.core.Bitmon
import org.bitmon.core.BitmonBinary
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

    fun getLocalIpAddresses(): Set<String> {
        val ips = mutableSetOf("127.0.0.1", "localhost", "0.0.0.0", "::1")
        try {
            val interfaces = java.net.NetworkInterface.getNetworkInterfaces()
            while (interfaces.hasMoreElements()) {
                val iface = interfaces.nextElement()
                for (addr in iface.inetAddresses) {
                    val host = addr.hostAddress ?: continue
                    ips.add(host.split("%")[0])
                }
            }
        } catch (_: Exception) {}
        return ips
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

        val localIps = getLocalIpAddresses()
        val myModel = android.os.Build.MODEL ?: "Android"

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
                    val cleanIp = ip.split("%")[0]
                    val node = DiscoveryParser.parse(json, cleanIp)

                    if (node != null && node.type == "ANNOUNCE") {
                        // Ignora respostas emitidas pelo próprio celular (loopback ou beacon local)
                        if (localIps.contains(cleanIp) || node.nodeId == "Celular ($myModel)" || node.nodeId.startsWith("Celular")) {
                            continue
                        }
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

        val localIps = getLocalIpAddresses()
        val myModel = android.os.Build.MODEL ?: "Android"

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
                    val cleanIp = ip.split("%")[0]
                    val node = DiscoveryParser.parse(json, cleanIp)

                    if (node != null && node.type == "FOUND") {
                        if (localIps.contains(cleanIp) || node.nodeId == "Celular ($myModel)" || node.nodeId.startsWith("Celular")) {
                            continue
                        }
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

    private var beaconJob: kotlinx.coroutines.Job? = null
    private var beaconSocket: java.net.MulticastSocket? = null
    private var beaconLock: WifiManager.MulticastLock? = null

    /**
     * Inicia o Beacon em segundo plano enquanto o app está aberto.
     * Permite que o PC encontre o celular na varredura de rede local (UDP 9999)
     * e realize o checkout/transporte diretamente via rede.
     */
    fun startBeacon(
        scope: kotlinx.coroutines.CoroutineScope,
        getActiveBitmon: () -> Bitmon?,
        onCheckoutByRemote: () -> Unit,
        onBitmonReceived: (Bitmon) -> Unit = {}
    ) {
        stopBeacon()
        beaconJob = scope.launch(Dispatchers.IO) {
            try {
                beaconLock = wifiManager?.createMulticastLock("bitmon_beacon")
                beaconLock?.setReferenceCounted(true)
                beaconLock?.acquire()

                val mcastSocket = java.net.MulticastSocket(DISCOVERY_PORT).apply {
                    reuseAddress = true
                    soTimeout = 1000
                }
                beaconSocket = mcastSocket

                try {
                    val mcastGroup = InetAddress.getByName(MULTICAST_IPV4)
                    mcastSocket.joinGroup(mcastGroup)
                } catch (_: Exception) {}

                val buf = ByteArray(2048)
                while (isActive) {
                    val packet = DatagramPacket(buf, buf.size)
                    try {
                        mcastSocket.receive(packet)
                        val text = String(packet.data, 0, packet.length, Charsets.UTF_8)
                        val mon = getActiveBitmon()
                        if (text.contains("\"DISCOVER\"")) {
                            val bList = if (mon != null) "\"${mon.name}\"" else ""
                            val b64 = if (mon != null) android.util.Base64.encodeToString(BitmonBinary.pack(mon), android.util.Base64.NO_WRAP) else ""
                            val model = android.os.Build.MODEL ?: "Android"
                            val resp = """{"type":"ANNOUNCE","node_id":"Celular ($model)","http_port":8081,"bitmons":[$bList],"b64":"$b64"}"""
                            val respBytes = resp.toByteArray(Charsets.UTF_8)
                            val replyPacket = DatagramPacket(respBytes, respBytes.size, packet.socketAddress)
                            mcastSocket.send(replyPacket)
                        } else if (text.contains("\"CHECKOUT\"") || text.contains("\"TAKE\"")) {
                            if (mon != null) {
                                val b64 = android.util.Base64.encodeToString(BitmonBinary.pack(mon), android.util.Base64.NO_WRAP)
                                val resp = """{"type":"CHECKOUT_OK","name":"${mon.name}","b64":"$b64"}"""
                                val respBytes = resp.toByteArray(Charsets.UTF_8)
                                mcastSocket.send(DatagramPacket(respBytes, respBytes.size, packet.socketAddress))

                                withContext(Dispatchers.Main) {
                                    onCheckoutByRemote()
                                }
                            }
                        } else if (text.contains("\"SEND\"") || text.contains("\"PUSH\"") || text.contains("\"DEPOSIT\"")) {
                            val b64 = DiscoveryParser.extractStringField(text, "b64")
                            if (!b64.isNullOrEmpty()) {
                                try {
                                    val raw = android.util.Base64.decode(b64, android.util.Base64.DEFAULT)
                                    if (raw.size == BitmonBinary.PACKET_SIZE) {
                                        val receivedMon = BitmonBinary.unpack(raw)
                                        val resp = """{"type":"SEND_OK","name":"${receivedMon.name}"}"""
                                        val respBytes = resp.toByteArray(Charsets.UTF_8)
                                        mcastSocket.send(DatagramPacket(respBytes, respBytes.size, packet.socketAddress))

                                        withContext(Dispatchers.Main) {
                                            onBitmonReceived(receivedMon)
                                        }
                                    }
                                } catch (_: Exception) {}
                            }
                        }
                    } catch (_: SocketTimeoutException) {
                        // continua loop
                    } catch (_: Exception) {
                        if (!isActive) break
                    }
                }
            } catch (_: Exception) {
                // Porta ocupada ou sem permissão
            } finally {
                try { beaconSocket?.close() } catch (_: Exception) {}
                beaconSocket = null
                if (beaconLock?.isHeld == true) {
                    beaconLock?.release()
                }
                beaconLock = null
            }
        }
    }

    fun stopBeacon() {
        beaconJob?.cancel()
        beaconJob = null
        try { beaconSocket?.close() } catch (_: Exception) {}
        beaconSocket = null
        if (beaconLock?.isHeld == true) {
            beaconLock?.release()
        }
        beaconLock = null
    }
}
