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
import org.bitmon.core.BitmonStorage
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
    private lateinit var btnFeed: Button
    private lateinit var btnPlay: Button
    private lateinit var btnCheckout: Button
    private lateinit var btnCheckin: Button

    private var activeBitmon: Bitmon? = null
    private var lastHostIp: String? = null
    private var lastHostPort: Int = 8081

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        discoveryManager = LanDiscoveryManager(this)

        petNameText = findViewById(R.id.petNameText)
        petStatsText = findViewById(R.id.petStatsText)
        petStatusText = findViewById(R.id.petStatusText)
        txtResults = findViewById(R.id.txtResults)
        editSearchTarget = findViewById(R.id.editSearchTarget)
        btnFeed = findViewById(R.id.btnFeed)
        btnPlay = findViewById(R.id.btnPlay)
        btnCheckout = findViewById(R.id.btnCheckout)
        btnCheckin = findViewById(R.id.btnCheckin)

        val btnScanLan = findViewById<Button>(R.id.btnScanLan)
        val btnLocate = findViewById<Button>(R.id.btnLocate)

        // 1. Inicializa o estado da sala celular a partir do armazenamento local
        initLocalRoomState()

        btnScanLan.setOnClickListener {
            performLanScan()
        }

        btnLocate.setOnClickListener {
            val query = editSearchTarget.text.toString().trim()
            if (query.isNotEmpty()) {
                handleSearchOrDirectIp(query)
            } else {
                Toast.makeText(this, "Digite o IP do PC ou o nome do Bitmon", Toast.LENGTH_SHORT).show()
            }
        }

        btnFeed.setOnClickListener {
            feedActiveBitmon()
        }

        btnPlay.setOnClickListener {
            playActiveBitmon()
        }

        btnCheckout.setOnClickListener {
            relocateToPhone()
        }

        btnCheckin.setOnClickListener {
            returnToPc()
        }

        // Auto-scan on launch
        performLanScan()
    }

    private fun initLocalRoomState() {
        val stored = BitmonStorage.loadCarrier(filesDir)
        if (stored != null) {
            activeBitmon = stored
            updatePetDisplay()
            btnFeed.isEnabled = true
            btnPlay.isEnabled = true
            btnCheckout.isEnabled = false
            btnCheckin.isEnabled = (lastHostIp != null)
        } else {
            showEmptyRoomDisplay()
        }
    }

    private fun showEmptyRoomDisplay() {
        petNameText.text = "🏠 [Sala Celular Vazia]"
        petStatsText.text = "Fome: -- | Energia: -- | Felicidade: -- | XP: --"
        petStatusText.text = "Status: Aguardando transporte de Bitmon do PC"
        btnFeed.isEnabled = false
        btnPlay.isEnabled = false
        btnCheckout.isEnabled = (lastHostIp != null)
        btnCheckin.isEnabled = false
    }

    private fun handleSearchOrDirectIp(input: String) {
        val ipRegex = Regex("""^(\d{1,3}\.){3}\d{1,3}(:\d+)?$""")
        if (ipRegex.matches(input)) {
            val parts = input.split(":")
            val ip = parts[0]
            val port = if (parts.size > 1) parts[1].toIntOrNull() ?: 8081 else 8081
            connectDirectIp(ip, port)
        } else {
            performLocate(input)
        }
    }

    private fun connectDirectIp(ip: String, port: Int) {
        txtResults.text = "🔌 Conectando diretamente ao PC via HTTP em $ip:$port..."
        scope.launch {
            val res = BitmonClient.fetchBitmon(ip, port)
            res.onSuccess { mon ->
                lastHostIp = ip
                lastHostPort = port
                txtResults.text = "✅ Conectado ao PC ($ip:$port)!\n\n" +
                        "• Criatura no PC: ${mon.name} (Nível ${mon.level})\n" +
                        "• Status da sala PC: ${if (mon.healthStatus == 3) "📦 Ausente em outra sala" else "🟢 Ativo no PC"}\n\n" +
                        "Clique em '🚀 Transportar para o Celular' para movê-lo para esta sala."
                if (activeBitmon == null) {
                    btnCheckout.isEnabled = true
                } else {
                    btnCheckin.isEnabled = true
                }
                Toast.makeText(this@MainActivity, "PC conectado em $ip:$port!", Toast.LENGTH_SHORT).show()
            }.onFailure { err ->
                txtResults.text = "❌ Erro ao conectar em $ip:$port:\n${err.message}\n\n" +
                        "Dicas de conexão direta:\n" +
                        "1. Certifique-se de que o portal está rodando no PC:\n" +
                        "   ./bitmon portal draco.bitmon\n" +
                        "2. Verifique se o IP informado é o IP do computador na rede local (ex: 192.168.1.X)."
                Toast.makeText(this@MainActivity, "Falha na conexão direta", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun performLanScan() {
        txtResults.text = "🔍 Escaneando rede local (UDP 9999)..."
        val foundNodes = mutableListOf<DiscoveredNode>()

        scope.launch {
            discoveryManager.scan(timeoutMs = 2000) { node ->
                foundNodes.add(node)
                lastHostIp = node.ip
                lastHostPort = node.httpPort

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

                if (activeBitmon == null) {
                    btnCheckout.isEnabled = true
                } else {
                    btnCheckin.isEnabled = true
                }
            }

            if (foundNodes.isEmpty()) {
                txtResults.text = "Nenhum nó Bitmon respondeu ao broadcast UDP 9999.\n\n" +
                        "💡 DICA DE ROTEADOR WI-FI:\n" +
                        "Se o seu roteador Wi-Fi bloquear broadcasts entre Wi-Fi e cabo Ethernet:\n" +
                        "Digite o IP do PC no campo acima (ex: 192.168.1.3:8081) e clique em Buscar para conectar diretamente!"
            }
        }
    }

    private fun performLocate(target: String) {
        txtResults.text = "📡 Perguntando na LAN: Onde está o Bitmon '$target'?..."
        scope.launch {
            discoveryManager.locate(target, timeoutMs = 2500) { node ->
                lastHostIp = node.ip
                lastHostPort = node.httpPort
                txtResults.text = "🎉 LOCALIZADO!\n\n" +
                        "Monstro: $target\n" +
                        "Hospedeiro: ${node.nodeId}\n" +
                        "Endereço: ${node.ip}:${node.httpPort}\n\n" +
                        "Clique em '🚀 Transportar para o Celular' para embarcá-lo."
                if (activeBitmon == null) {
                    btnCheckout.isEnabled = true
                } else {
                    btnCheckin.isEnabled = true
                }
            }
        }
    }

    private fun relocateToPhone() {
        val ip = lastHostIp
        if (ip == null) {
            Toast.makeText(this, "Conecte-se a um PC primeiro (digite o IP ou use o Radar)", Toast.LENGTH_SHORT).show()
            return
        }

        txtResults.text = "🚀 Transportando Bitmon do PC para a Sala Celular..."
        scope.launch {
            val res = BitmonClient.checkoutBitmon(ip, lastHostPort)
            res.onSuccess { mon ->
                activeBitmon = mon
                BitmonStorage.saveCarrier(filesDir, mon)
                updatePetDisplay()
                btnFeed.isEnabled = true
                btnPlay.isEnabled = true
                btnCheckout.isEnabled = false
                btnCheckin.isEnabled = true

                txtResults.text = "🎒 ${mon.name} transportado para o celular!\n\n" +
                        "• Sala PC: Bloqueada com status 'Ausente em outra sala'\n" +
                        "• Sala Celular: Ativa e autônoma (100% offline)\n" +
                        "• O arquivo foi salvo no celular e persiste mesmo após reiniciar."
                Toast.makeText(this@MainActivity, "🚀 ${mon.name} transportado para o celular!", Toast.LENGTH_LONG).show()
            }.onFailure { err ->
                txtResults.text = "❌ Falha no transporte: ${err.message}"
                Toast.makeText(this@MainActivity, "Falha: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun returnToPc() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon na sala celular para devolver", Toast.LENGTH_SHORT).show()
            return
        }
        val ip = lastHostIp
        if (ip == null) {
            Toast.makeText(this, "Informe o IP do PC para devolver", Toast.LENGTH_SHORT).show()
            return
        }

        txtResults.text = "🏠 Devolvendo ${mon.name} para a Sala PC ($ip:$lastHostPort)..."
        scope.launch {
            val res = BitmonClient.sendBitmon(ip, lastHostPort, mon)
            res.onSuccess {
                BitmonStorage.clearCarrier(filesDir)
                val returnedName = mon.name
                activeBitmon = null
                showEmptyRoomDisplay()

                txtResults.text = "🏠 $returnedName devolvido com sucesso à Sala PC!\n\n" +
                        "• Sala Celular: Vazia\n" +
                        "• Sala PC: Reativada com status Normal e novo XP/geração acumulados no celular."
                Toast.makeText(this@MainActivity, "🏠 $returnedName devolvido ao PC!", Toast.LENGTH_LONG).show()
            }.onFailure { err ->
                txtResults.text = "❌ Falha ao devolver: ${err.message}\nO Bitmon permanece seguro no celular."
                Toast.makeText(this@MainActivity, "Falha na devolução: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun feedActiveBitmon() {
        val mon = activeBitmon ?: run {
            Toast.makeText(this, "Nenhum Bitmon nesta sala", Toast.LENGTH_SHORT).show()
            return
        }

        val newHunger = (mon.hunger - 20).coerceAtLeast(0)
        val newGen = mon.generation + 1
        val updated = mon.copy(
            hunger = newHunger,
            generation = newGen,
            lastCareTimestamp = System.currentTimeMillis() / 1000
        )
        activeBitmon = updated
        BitmonStorage.saveCarrier(filesDir, updated)
        updatePetDisplay()
        Toast.makeText(this, "🍖 ${mon.name} foi alimentado!", Toast.LENGTH_SHORT).show()
    }

    private fun playActiveBitmon() {
        val mon = activeBitmon ?: run {
            Toast.makeText(this, "Nenhum Bitmon nesta sala", Toast.LENGTH_SHORT).show()
            return
        }

        val newHappy = (mon.happiness + 15).coerceAtMost(100)
        val newEnergy = (mon.energy - 10).coerceAtLeast(0)
        val newXp = mon.xp + 25
        val newGen = mon.generation + 1
        val updated = mon.copy(
            happiness = newHappy,
            energy = newEnergy,
            xp = newXp,
            generation = newGen,
            lastCareTimestamp = System.currentTimeMillis() / 1000
        )
        activeBitmon = updated
        BitmonStorage.saveCarrier(filesDir, updated)
        updatePetDisplay()
        Toast.makeText(this, "⚽ Brincou com ${mon.name}! (+25 XP)", Toast.LENGTH_SHORT).show()
    }

    private fun updatePetDisplay() {
        val mon = activeBitmon ?: return
        petNameText.text = "👾 ${mon.name} (Nível ${mon.level})"
        petStatsText.text = "Fome: ${mon.hunger}% | Energia: ${mon.energy}% | Felicidade: ${mon.happiness}% | XP: ${mon.xp}"
        petStatusText.text = "Status: 🎒 Na Sala Celular (Offline) - Gen #${mon.generation}"
    }
}
