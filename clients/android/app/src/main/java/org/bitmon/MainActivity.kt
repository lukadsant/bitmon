package org.bitmon

import android.app.Activity
import android.os.Bundle
import android.view.View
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
    private lateinit var petAvatarEmoji: TextView
    private lateinit var txtResults: TextView
    private lateinit var editSearchTarget: EditText
    private lateinit var btnFeed: View
    private lateinit var btnPlay: View
    private lateinit var btnCheckout: View
    private lateinit var btnCheckin: View
    private lateinit var btnScanLan: View
    private lateinit var btnCloudRelayCard: View
    private lateinit var editRelayServer: EditText
    private lateinit var editTradeCode: EditText
    private lateinit var btnClaimRelay: Button
    private lateinit var btnDepositRelay: Button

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
        petAvatarEmoji = findViewById(R.id.petAvatarEmoji)
        txtResults = findViewById(R.id.txtResults)
        editSearchTarget = findViewById(R.id.editSearchTarget)
        btnFeed = findViewById(R.id.btnFeed)
        btnPlay = findViewById(R.id.btnPlay)
        btnCheckout = findViewById(R.id.btnCheckout)
        btnCheckin = findViewById(R.id.btnCheckin)
        btnScanLan = findViewById(R.id.btnScanLan)
        btnCloudRelayCard = findViewById(R.id.btnCloudRelayCard)
        editRelayServer = findViewById(R.id.editRelayServer)
        editTradeCode = findViewById(R.id.editTradeCode)
        btnClaimRelay = findViewById(R.id.btnClaimRelay)
        btnDepositRelay = findViewById(R.id.btnDepositRelay)

        val btnLocate = findViewById<Button>(R.id.btnLocate)
        val pillScan = findViewById<View>(R.id.pillScan)
        val pillCloud = findViewById<View>(R.id.pillCloud)
        val pillPet = findViewById<View>(R.id.pillPet)
        val pillPc = findViewById<View>(R.id.pillPc)
        val pillStatus = findViewById<View>(R.id.pillStatus)

        // 1. Inicializa o estado da sala celular a partir do armazenamento local
        initLocalRoomState()

        btnScanLan.setOnClickListener {
            performLanScan()
        }

        btnCloudRelayCard.setOnClickListener {
            editTradeCode.requestFocus()
            Toast.makeText(this, "Digite o código 4G ou clique em Depositar!", Toast.LENGTH_SHORT).show()
        }

        pillScan.setOnClickListener { performLanScan() }
        pillCloud.setOnClickListener { editTradeCode.requestFocus() }
        pillPet.setOnClickListener { feedActiveBitmon() }
        pillPc.setOnClickListener { relocateToPhone() }
        pillStatus.setOnClickListener {
            Toast.makeText(this, "Bitmon Mobile Carrier • Design Pastel Ativo", Toast.LENGTH_SHORT).show()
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

        btnDepositRelay.setOnClickListener {
            depositActiveBitmonToRelay()
        }

        btnClaimRelay.setOnClickListener {
            claimBitmonFromRelay()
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
            btnDepositRelay.isEnabled = true
        } else {
            showEmptyRoomDisplay()
        }
    }

    private fun showEmptyRoomDisplay() {
        petNameText.text = "[Sala Vazia]"
        petStatsText.text = "Fome: -- | Energia: -- | Feliz: --"
        petStatusText.text = "Aguardando Bitmon..."
        petAvatarEmoji.text = "💤"
        btnFeed.isEnabled = false
        btnPlay.isEnabled = false
        btnCheckout.isEnabled = (lastHostIp != null)
        btnCheckin.isEnabled = false
        btnDepositRelay.isEnabled = false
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
        petNameText.text = mon.name
        petStatsText.text = "Fome: ${mon.hunger}% | Energia: ${mon.energy}% | Feliz: ${mon.happiness}%"
        petStatusText.text = "Nível ${mon.level} • Sala Celular • Gen #${mon.generation}"
        btnDepositRelay.isEnabled = true

        val emoji = when (mon.speciesId.toInt()) {
            1 -> "🦎"
            2 -> "🐶"
            3 -> "🐱"
            4 -> "🦅"
            5 -> "🐢"
            6 -> "🐠"
            7 -> "🐵"
            8 -> "🐍"
            9 -> "🦊"
            10 -> "🐉"
            11 -> "🐻"
            12 -> "🦁"
            13 -> "🐙"
            14 -> "☀️"
            else -> "👾"
        }
        petAvatarEmoji.text = emoji
    }

    private fun depositActiveBitmonToRelay() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon na sala celular para depositar", Toast.LENGTH_SHORT).show()
            return
        }

        val relayUrl = editRelayServer.text.toString().trim().ifEmpty { "http://192.168.1.3:8082" }
        txtResults.text = "☁️ Enviando ${mon.name} para o servidor Relay ($relayUrl)..."

        scope.launch {
            val res = BitmonClient.depositToRelay(relayUrl, mon, ttlMin = 10)
            res.onSuccess { drop ->
                BitmonStorage.clearCarrier(filesDir)
                val depositedName = mon.name
                activeBitmon = null
                showEmptyRoomDisplay()

                editTradeCode.setText(drop.code)

                txtResults.text = "🚀 BITMON DEPOSITADO NA NUVEM COM SUCESSO!\n\n" +
                        "• Criatura: $depositedName (Nível ${drop.level})\n" +
                        "• 🔑 CÓDIGO DE RESGATE: ${drop.code}\n" +
                        "• 🛡️ CancelKey: ${drop.cancelKey}\n" +
                        "• ⏳ Validade: ${drop.expiresInSec / 60} minutos\n\n" +
                        "Passe este código para quem for resgatar (mesmo no 4G ou em outra cidade)!"
                Toast.makeText(this@MainActivity, "🔑 Código: ${drop.code}", Toast.LENGTH_LONG).show()
            }.onFailure { err ->
                txtResults.text = "❌ Falha no depósito na nuvem: ${err.message}\nO Bitmon permanece seguro no celular."
                Toast.makeText(this@MainActivity, "Erro no Relay: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun claimBitmonFromRelay() {
        val code = editTradeCode.text.toString().trim()
        if (code.isEmpty()) {
            Toast.makeText(this, "Digite o código de 6 dígitos para resgatar", Toast.LENGTH_SHORT).show()
            return
        }

        val relayUrl = editRelayServer.text.toString().trim().ifEmpty { "http://192.168.1.3:8082" }
        txtResults.text = "☁️ Resgatando Bitmon da nuvem com código '$code' ($relayUrl)..."

        scope.launch {
            val res = BitmonClient.claimFromRelay(relayUrl, code)
            res.onSuccess { mon ->
                activeBitmon = mon
                BitmonStorage.saveCarrier(filesDir, mon)
                updatePetDisplay()
                btnFeed.isEnabled = true
                btnPlay.isEnabled = true
                btnCheckout.isEnabled = false
                btnCheckin.isEnabled = (lastHostIp != null)
                btnDepositRelay.isEnabled = true

                txtResults.text = "🎉 RESGATADO COM SUCESSO!\n\n" +
                        "• Criatura: ${mon.name} (Nível ${mon.level})\n" +
                        "• Integridade: CRC32 verificado (64 bytes legítimos)\n" +
                        "• Salvo na sala do celular e pronto para brincar/alimentar (100% offline)!"
                Toast.makeText(this@MainActivity, "🎉 ${mon.name} resgatado da nuvem!", Toast.LENGTH_LONG).show()
            }.onFailure { err ->
                txtResults.text = "❌ Erro ao resgatar da nuvem:\n${err.message}\n\nVerifique se o código foi digitado corretamente ou se expirou."
                Toast.makeText(this@MainActivity, "Falha: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }
}
