package org.bitmon

import android.app.Activity
import android.os.Bundle
import android.widget.Button
import android.widget.EditText
import android.widget.TextView
import android.widget.Toast
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import org.bitmon.core.Bitmon
import org.bitmon.core.BitmonBinary
import org.bitmon.core.DiscoveredNode
import org.bitmon.network.BitmonClient
import org.bitmon.network.LanDiscoveryManager

class MainActivity : Activity() {

    private val scope = CoroutineScope(Dispatchers.Main + Job())
    private lateinit var discoveryManager: LanDiscoveryManager

    private lateinit var petNameText: TextView
    private lateinit var petStatsText: TextView
    private lateinit var petStatusText: TextView
    private lateinit var txtResults: TextView
    private lateinit var editSearchTarget: EditText
    private lateinit var btnSyncPc: Button

    private var activeBitmon: Bitmon? = null
    private var lastHostIp: String? = null
    private var lastHostPort: Int = 8080

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        discoveryManager = LanDiscoveryManager(this)

        petNameText = findViewById(R.id.petNameText)
        petStatsText = findViewById(R.id.petStatsText)
        petStatusText = findViewById(R.id.petStatusText)
        txtResults = findViewById(R.id.txtResults)
        editSearchTarget = findViewById(R.id.editSearchTarget)
        btnSyncPc = findViewById(R.id.btnSyncPc)

        val btnScanLan = findViewById<Button>(R.id.btnScanLan)
        val btnLocate = findViewById<Button>(R.id.btnLocate)
        val btnFeed = findViewById<Button>(R.id.btnFeed)
        val btnPlay = findViewById<Button>(R.id.btnPlay)

        btnScanLan.setOnClickListener {
            performLanScan()
        }

        btnLocate.setOnClickListener {
            val query = editSearchTarget.text.toString().trim()
            if (query.isNotEmpty()) {
                performLocate(query)
            } else {
                Toast.makeText(this, "Digite o nome ou ID do Bitmon", Toast.LENGTH_SHORT).show()
            }
        }

        btnFeed.setOnClickListener {
            feedActiveBitmon()
        }

        btnPlay.setOnClickListener {
            playActiveBitmon()
        }

        btnSyncPc.setOnClickListener {
            syncWithPc()
        }

        // Auto-scan on launch
        performLanScan()
    }

    private fun performLanScan() {
        txtResults.text = "🔍 Escaneando rede local (UDP 9999)..."
        val foundNodes = mutableListOf<DiscoveredNode>()

        scope.launch {
            discoveryManager.scan(timeoutMs = 2000) { node ->
                foundNodes.add(node)
                val sb = StringBuilder()
                sb.append("✨ Nós Bitmon Detectados (${foundNodes.size}):\n\n")
                for (n in foundNodes) {
                    sb.append("• ${n.nodeId} (${n.ip}:${n.httpPort})\n")
                    if (n.bitmons.isNotEmpty()) {
                        sb.append("  Criaturas: ${n.bitmons.joinToString(", ")}\n")
                    }
                    sb.append("\n")
                }
                txtResults.text = sb.toString()

                // If creature resident on this node and we don't have one yet, download it
                if (activeBitmon == null && node.bitmons.isNotEmpty()) {
                    downloadFromNode(node)
                }
            }

            if (foundNodes.isEmpty()) {
                txtResults.text = "Nenhum nó Bitmon respondeu ao broadcast UDP 9999.\n\nVerifique se o PC está executando 'bitmon portal <arquivo>' na mesma rede Wi-Fi."
            }
        }
    }

    private fun performLocate(target: String) {
        txtResults.text = "📡 Perguntando na LAN: Onde está o Bitmon '$target'?..."
        scope.launch {
            discoveryManager.locate(target, timeoutMs = 2500) { node ->
                txtResults.text = "🎉 LOCALIZADO!\n\n" +
                        "Monstro: $target\n" +
                        "Hospedeiro: ${node.nodeId}\n" +
                        "Endereço: ${node.ip}:${node.httpPort}\n" +
                        "Baixando criatura diretamente via LAN..."
                downloadFromNode(node)
            }
        }
    }

    private fun downloadFromNode(node: DiscoveredNode) {
        lastHostIp = node.ip
        lastHostPort = node.httpPort
        scope.launch {
            val res = BitmonClient.fetchBitmon(node.ip, node.httpPort)
            res.onSuccess { mon ->
                activeBitmon = mon
                updatePetDisplay()
                btnSyncPc.isEnabled = true
                Toast.makeText(this@MainActivity, "${mon.name} transferido para o celular!", Toast.LENGTH_LONG).show()
            }.onFailure { err ->
                Toast.makeText(this@MainActivity, "Erro ao baixar: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun feedActiveBitmon() {
        val mon = activeBitmon ?: run {
            Toast.makeText(this, "Carregue ou importe um Bitmon primeiro", Toast.LENGTH_SHORT).show()
            return
        }

        val newHunger = (mon.hunger - 20).coerceAtLeast(0)
        val newGen = mon.generation + 1
        activeBitmon = mon.copy(
            hunger = newHunger,
            generation = newGen,
            lastCareTimestamp = System.currentTimeMillis() / 1000
        )
        updatePetDisplay()
        Toast.makeText(this, "🍖 ${mon.name} foi alimentado!", Toast.LENGTH_SHORT).show()
    }

    private fun playActiveBitmon() {
        val mon = activeBitmon ?: run {
            Toast.makeText(this, "Carregue ou importe um Bitmon primeiro", Toast.LENGTH_SHORT).show()
            return
        }

        val newHappy = (mon.happiness + 15).coerceAtMost(100)
        val newEnergy = (mon.energy - 10).coerceAtLeast(0)
        val newXp = mon.xp + 25
        val newGen = mon.generation + 1
        activeBitmon = mon.copy(
            happiness = newHappy,
            energy = newEnergy,
            xp = newXp,
            generation = newGen,
            lastCareTimestamp = System.currentTimeMillis() / 1000
        )
        updatePetDisplay()
        Toast.makeText(this, "⚽ Brincou com ${mon.name}! (+25 XP)", Toast.LENGTH_SHORT).show()
    }

    private fun syncWithPc() {
        val mon = activeBitmon ?: return
        val ip = lastHostIp ?: return

        scope.launch {
            val res = BitmonClient.sendBitmon(ip, lastHostPort, mon)
            res.onSuccess {
                Toast.makeText(this@MainActivity, "✨ ${mon.name} sincronizado com sucesso no PC!", Toast.LENGTH_LONG).show()
                petStatusText.text = "Status: Sincronizado com PC ($ip:$lastHostPort)"
            }.onFailure { err ->
                Toast.makeText(this@MainActivity, "Falha na sincronização: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun updatePetDisplay() {
        val mon = activeBitmon ?: return
        petNameText.text = "👾 ${mon.name} (Nível ${mon.level})"
        petStatsText.text = "Fome: ${mon.hunger}% | Energia: ${mon.energy}% | Felicidade: ${mon.happiness}% | XP: ${mon.xp}"
        petStatusText.text = "Status: No Celular (Geração #${mon.generation})"
    }
}
