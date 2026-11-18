package org.bitmon.core

import org.junit.jupiter.api.Test
import kotlin.test.assertEquals
import kotlin.test.assertTrue

class DiscoveryProtocolTest {

    @Test
    fun testParseAnnounceDatagram() {
        val json = """{"type":"ANNOUNCE","node_id":"PC-Gaming","http_port":8081,"bitmons":["Draco","dna:48517991"]}"""
        val node = DiscoveryParser.parse(json, "192.168.1.3")

        assertEquals("PC-Gaming", node?.nodeId)
        assertEquals("192.168.1.3", node?.ip)
        assertEquals(8081, node?.httpPort)
        assertEquals(2, node?.bitmons?.size)
        assertTrue(node?.bitmons?.contains("Draco") == true)
    }

    @Test
    fun testParseFoundDatagram() {
        val json = """{"type":"FOUND","node_id":"PC-Gaming","http_port":8081,"target":"Draco","bitmons":["Draco"]}"""
        val node = DiscoveryParser.parse(json, "192.168.1.3")

        assertEquals("PC-Gaming", node?.nodeId)
        assertEquals("Draco", node?.target)
        assertEquals(8081, node?.httpPort)
    }

    @Test
    fun testMalformedDatagramGracefullyIgnored() {
        val garbage = "Not JSON data"
        val node = DiscoveryParser.parse(garbage, "192.168.1.5")
        assertEquals(null, node)
    }
}
