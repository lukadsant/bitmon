package org.bitmon.core

data class Bitmon(
    val magic: String = "BM",
    val version: Int = 1,
    val speciesId: Int,
    val name: String,
    val xp: Long,
    val level: Int,
    val hunger: Int,
    val energy: Int,
    val happiness: Int,
    val healthStatus: Int,
    val branchId: Int,
    val generation: Long,
    val birthTimestamp: Long,
    val lastCareTimestamp: Long,
    val genesisDna: ByteArray,
    val checksum: Long = 0L
) {
    override fun equals(other: Any?): Boolean {
        if (this === other) return true
        if (javaClass != other?.javaClass) return false
        other as Bitmon
        return magic == other.magic &&
                version == other.version &&
                speciesId == other.speciesId &&
                name == other.name &&
                xp == other.xp &&
                level == other.level &&
                hunger == other.hunger &&
                energy == other.energy &&
                happiness == other.happiness &&
                healthStatus == other.healthStatus &&
                branchId == other.branchId &&
                generation == other.generation &&
                birthTimestamp == other.birthTimestamp &&
                lastCareTimestamp == other.lastCareTimestamp &&
                genesisDna.contentEquals(other.genesisDna) &&
                checksum == other.checksum
    }

    override fun hashCode(): Int {
        var result = magic.hashCode()
        result = 31 * result + version
        result = 31 * result + speciesId
        result = 31 * result + name.hashCode()
        result = 31 * result + xp.hashCode()
        result = 31 * result + level
        result = 31 * result + hunger
        result = 31 * result + energy
        result = 31 * result + happiness
        result = 31 * result + healthStatus
        result = 31 * result + branchId
        result = 31 * result + generation.hashCode()
        result = 31 * result + birthTimestamp.hashCode()
        result = 31 * result + lastCareTimestamp.hashCode()
        result = 31 * result + genesisDna.contentHashCode()
        result = 31 * result + checksum.hashCode()
        return result
    }

    /**
     * Simula a passagem do tempo real na criatura (Tamagotchi Engine).
     * Incrementa fome (+1 a cada 60s), drena energia (-1 a cada 180s)
     * e reduz felicidade caso faminto.
     * Não altera o estado se estiver em viagem (healthStatus == 3).
     */
    fun simulateTimePassage(nowUnixSec: Long = System.currentTimeMillis() / 1000): Bitmon {
        if (healthStatus == 3) return this // HEALTH_IN_TRANSIT: criatura congelada em viagem
        if (lastCareTimestamp <= 0L || nowUnixSec <= lastCareTimestamp) return this

        val elapsedSec = nowUnixSec - lastCareTimestamp
        if (elapsedSec < 30) return this // Evita jitter de frações de segundo

        val minutes = (elapsedSec / 60).toInt()
        if (minutes <= 0) return this

        // +1 de fome a cada 60 segundos (até 100)
        val newHunger = (hunger + minutes).coerceAtMost(100)

        // -1 de energia a cada 180 segundos (3 minutos)
        val energyLoss = (elapsedSec / 180).toInt()
        val newEnergy = (energy - energyLoss).coerceAtLeast(0)

        // Perda de felicidade se faminto (fome >= 75)
        var newHappiness = happiness
        if (newHunger >= 75) {
            val happyLoss = (elapsedSec / 120).toInt()
            newHappiness = (happiness - happyLoss).coerceAtLeast(0)
        }

        // Se fome extrema (>= 90), adoece
        val newHealth = if (newHunger >= 90) 2 else healthStatus

        return this.copy(
            hunger = newHunger,
            energy = newEnergy,
            happiness = newHappiness,
            healthStatus = newHealth,
            lastCareTimestamp = nowUnixSec
        )
    }
}
