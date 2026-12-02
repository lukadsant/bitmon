package org.bitmon.core

import org.junit.jupiter.api.Test
import kotlin.test.assertEquals

class BitmonSimulationTest {

    @Test
    fun testTimePassageDegradation() {
        val t0 = 1000000L
        val pet = Bitmon(
            speciesId = 1,
            name = "Draco",
            xp = 10L,
            level = 5,
            hunger = 20,
            energy = 80,
            happiness = 90,
            healthStatus = 0,
            branchId = 1,
            generation = 1L,
            birthTimestamp = t0,
            lastCareTimestamp = t0,
            genesisDna = ByteArray(32)
        )

        // Passam 5 minutos (300 segundos): +5 fome, -1 energia
        val after5Min = pet.simulateTimePassage(nowUnixSec = t0 + 300)
        assertEquals(25, after5Min.hunger)
        assertEquals(79, after5Min.energy)
        assertEquals(90, after5Min.happiness)
        assertEquals(t0 + 300, after5Min.lastCareTimestamp)

        // Passam 60 minutos (3600 segundos): +60 fome (chega a 80), -20 energia (chega a 60), perde felicidade
        val after60Min = pet.simulateTimePassage(nowUnixSec = t0 + 3600)
        assertEquals(80, after60Min.hunger)
        assertEquals(60, after60Min.energy)
        assertEquals(true, after60Min.happiness < 90)

        // Se estiver em viagem (healthStatus == 3), não deve degradar
        val inTransit = pet.copy(healthStatus = 3)
        val afterTransit = inTransit.simulateTimePassage(nowUnixSec = t0 + 7200)
        assertEquals(20, afterTransit.hunger)
        assertEquals(80, afterTransit.energy)
        assertEquals(t0, afterTransit.lastCareTimestamp)
    }
}
