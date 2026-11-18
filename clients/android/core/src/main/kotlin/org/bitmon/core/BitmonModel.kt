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
}
