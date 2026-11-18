package org.bitmon.core

data class DiscoveredNode(
    val type: String,
    val nodeId: String,
    val ip: String,
    val httpPort: Int,
    val bitmons: List<String> = emptyList(),
    val target: String? = null
)

object DiscoveryParser {

    /**
     * Parses a Bitmon JSON discovery datagram without requiring external libraries.
     */
    fun parse(jsonStr: String, remoteIp: String): DiscoveredNode? {
        val trimmed = jsonStr.trim()
        if (!trimmed.startsWith("{") || !trimmed.endsWith("}")) {
            return null
        }

        try {
            val type = extractStringField(trimmed, "type") ?: return null
            val nodeId = extractStringField(trimmed, "node_id") ?: "Unknown-Node"
            val httpPort = extractIntField(trimmed, "http_port") ?: 8080
            val target = extractStringField(trimmed, "target")
            val bitmons = extractStringArray(trimmed, "bitmons")

            return DiscoveredNode(
                type = type,
                nodeId = nodeId,
                ip = remoteIp,
                httpPort = httpPort,
                bitmons = bitmons,
                target = target
            )
        } catch (_: Exception) {
            return null
        }
    }

    private fun extractStringField(json: String, key: String): String? {
        val regex = Regex(""""$key"\s*:\s*"([^"]*)"""")
        return regex.find(json)?.groupValues?.get(1)
    }

    private fun extractIntField(json: String, key: String): Int? {
        val regex = Regex(""""$key"\s*:\s*(\d+)""")
        return regex.find(json)?.groupValues?.get(1)?.toIntOrNull()
    }

    private fun extractStringArray(json: String, key: String): List<String> {
        val arrayRegex = Regex(""""$key"\s*:\s*\[([^\]]*)\]""")
        val match = arrayRegex.find(json)?.groupValues?.get(1) ?: return emptyList()
        val itemRegex = Regex(""""([^"]*)"""")
        return itemRegex.findAll(match).map { it.groupValues[1] }.toList()
    }
}
