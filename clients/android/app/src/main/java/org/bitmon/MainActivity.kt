package org.bitmon

import android.animation.AnimatorSet
import android.animation.ObjectAnimator
import android.app.Activity
import android.os.Bundle
import android.view.View
import android.view.animation.AccelerateDecelerateInterpolator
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

    private lateinit var carrierViewLayout: View
    private lateinit var farmViewLayout: View

    private lateinit var petNameText: TextView
    private lateinit var petLevelText: TextView
    private lateinit var petHabitatStatusBadge: TextView
    private lateinit var petAvatarEmoji: TextView

    private lateinit var flaskHunger: View
    private lateinit var flaskHungerFill: View
    private lateinit var flaskEnergy: View
    private lateinit var flaskEnergyFill: View
    private lateinit var flaskHappy: View
    private lateinit var flaskHappyFill: View
    private lateinit var flaskXp: View
    private lateinit var flaskXpFill: View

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

    // Farm Mode Views (mobiledeisignfarm.jpg)
    private lateinit var btnExitFarm: Button
    private lateinit var farmPetAvatar: TextView
    private lateinit var farmPetNameBadge: TextView
    private lateinit var farmReactionEmoji: TextView
    private lateinit var btnFarmFeed: View
    private lateinit var btnFarmPlay: View
    private lateinit var btnFarmRest: View
    private lateinit var btnFarmPet: View

    private var activeBitmon: Bitmon? = null
    private var lastHostIp: String? = null
    private var lastHostPort: Int = 8081
    private var roamAnimatorSet: AnimatorSet? = null
    private var farmRoamAnimatorSet: AnimatorSet? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        discoveryManager = LanDiscoveryManager(this)

        carrierViewLayout = findViewById(R.id.carrierViewLayout)
        farmViewLayout = findViewById(R.id.farmViewLayout)

        petNameText = findViewById(R.id.petNameText)
        petLevelText = findViewById(R.id.petLevelText)
        petHabitatStatusBadge = findViewById(R.id.petHabitatStatusBadge)
        petAvatarEmoji = findViewById(R.id.petAvatarEmoji)

        flaskHunger = findViewById(R.id.flaskHunger)
        flaskHungerFill = findViewById(R.id.flaskHungerFill)
        flaskEnergy = findViewById(R.id.flaskEnergy)
        flaskEnergyFill = findViewById(R.id.flaskEnergyFill)
        flaskHappy = findViewById(R.id.flaskHappy)
        flaskHappyFill = findViewById(R.id.flaskHappyFill)
        flaskXp = findViewById(R.id.flaskXp)
        flaskXpFill = findViewById(R.id.flaskXpFill)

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
        val heroCard = findViewById<View>(R.id.heroCard)

        // Farm Views (Top-Down Nature Meadow)
        btnExitFarm = findViewById(R.id.btnExitFarm)
        farmPetAvatar = findViewById(R.id.farmPetAvatar)
        farmPetNameBadge = findViewById(R.id.farmPetNameBadge)
        farmReactionEmoji = findViewById(R.id.farmReactionEmoji)
        btnFarmFeed = findViewById(R.id.btnFarmFeed)
        btnFarmPlay = findViewById(R.id.btnFarmPlay)
        btnFarmRest = findViewById(R.id.btnFarmRest)
        btnFarmPet = findViewById(R.id.btnFarmPet)

        // Ao clicar no card do Bitmon (Habitat), transiciona para o Modo Fazenda!
        heroCard.setOnClickListener {
            openFarmMode()
        }

        btnExitFarm.setOnClickListener {
            closeFarmMode()
        }

        btnFarmFeed.setOnClickListener {
            feedActiveBitmon()
            showFarmReaction("🍖😋")
        }

        btnFarmPlay.setOnClickListener {
            playActiveBitmon()
            showFarmReaction("⚽🎉")
        }

        btnFarmRest.setOnClickListener {
            restActiveBitmon()
            showFarmReaction("💤✨")
        }

        btnFarmPet.setOnClickListener {
            petActiveBitmon()
        }

        // Inicializa o estado da sala celular a partir do armazenamento local
        initLocalRoomState()

        // Cliques nos Frascos de Líquido Superiores
        flaskHunger.setOnClickListener {
            feedActiveBitmon()
        }
        flaskEnergy.setOnClickListener {
            restActiveBitmon()
        }
        flaskHappy.setOnClickListener {
            playActiveBitmon()
        }
        flaskXp.setOnClickListener {
            val mon = activeBitmon
            if (mon != null) {
                Toast.makeText(this, "⭐ XP: ${mon.xp} | Nível: ${mon.level}", Toast.LENGTH_SHORT).show()
            }
        }

        // Cliques nos Cards de Ações (Grid 3 colunas)
        btnFeed.setOnClickListener {
            feedActiveBitmon()
        }

        btnPlay.setOnClickListener {
            playActiveBitmon()
        }

        btnCloudRelayCard.setOnClickListener {
            editTradeCode.requestFocus()
            Toast.makeText(this, "Digite o código 4G ou clique em Depositar!", Toast.LENGTH_SHORT).show()
        }

        btnCheckout.setOnClickListener {
            relocateToPhone()
        }

        btnCheckin.setOnClickListener {
            returnToPc()
        }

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

        btnDepositRelay.setOnClickListener {
            depositActiveBitmonToRelay()
        }

        btnClaimRelay.setOnClickListener {
            claimBitmonFromRelay()
        }

        // Auto-scan on launch
        performLanScan()
    }

    private fun openFarmMode() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Traga um Bitmon para passear na fazenda primeiro!", Toast.LENGTH_SHORT).show()
            return
        }

        farmPetNameBadge.text = "🐾 ${mon.name} • Fazenda"
        farmPetAvatar.text = petAvatarEmoji.text
        carrierViewLayout.visibility = View.GONE
        farmViewLayout.visibility = View.VISIBLE
        startFarmRoamingAnimation()
        Toast.makeText(this, "🌿 Bem-vindo à Fazenda Bitmon!", Toast.LENGTH_SHORT).show()
    }

    private fun closeFarmMode() {
        stopFarmRoamingAnimation()
        farmViewLayout.visibility = View.GONE
        carrierViewLayout.visibility = View.VISIBLE
        updatePetDisplay()
    }

    private fun startFarmRoamingAnimation() {
        farmRoamAnimatorSet?.cancel()

        // Ampla movimentação no campo aberto da fazenda (top-down)
        val animX = ObjectAnimator.ofFloat(farmPetAvatar, "translationX", -110f, 110f).apply {
            duration = 4400
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
            interpolator = AccelerateDecelerateInterpolator()
        }

        val animY = ObjectAnimator.ofFloat(farmPetAvatar, "translationY", -65f, 65f).apply {
            duration = 3200
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
            interpolator = AccelerateDecelerateInterpolator()
        }

        val animScale = ObjectAnimator.ofFloat(farmPetAvatar, "scaleX", 1f, -1f).apply {
            duration = 4400
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
        }

        farmRoamAnimatorSet = AnimatorSet().apply {
            playTogether(animX, animY, animScale)
            start()
        }
    }

    private fun stopFarmRoamingAnimation() {
        farmRoamAnimatorSet?.cancel()
        farmRoamAnimatorSet = null
    }

    private fun showFarmReaction(emoji: String) {
        farmReactionEmoji.text = emoji
        farmReactionEmoji.visibility = View.VISIBLE
        farmReactionEmoji.alpha = 1f
        farmReactionEmoji.translationY = farmPetAvatar.translationY - 30f
        farmReactionEmoji.translationX = farmPetAvatar.translationX

        farmReactionEmoji.animate()
            .translationYBy(-60f)
            .alpha(0f)
            .setDuration(1200)
            .withEndAction {
                farmReactionEmoji.visibility = View.INVISIBLE
            }
            .start()
    }

    private fun petActiveBitmon() {
        val mon = activeBitmon ?: return
        val newHappy = (mon.happiness + 20).coerceAtMost(100)
        val newXp = mon.xp + 20
        val updated = mon.copy(
            happiness = newHappy,
            xp = newXp,
            generation = mon.generation + 1,
            lastCareTimestamp = System.currentTimeMillis() / 1000
        )
        activeBitmon = updated
        BitmonStorage.saveCarrier(filesDir, updated)
        updatePetDisplay()
        showFarmReaction("💖🥰")
        Toast.makeText(this, "💖 Fez carinho em ${mon.name}! (+Feliz)", Toast.LENGTH_SHORT).show()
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
        stopHabitatRoamingAnimation()
        stopFarmRoamingAnimation()
        if (farmViewLayout.visibility == View.VISIBLE) {
            closeFarmMode()
        }

        petNameText.text = "[Sala Vazia]"
        petLevelText.text = " • Sem Bitmon"
        petHabitatStatusBadge.text = "Aguardando"
        petAvatarEmoji.text = "💤"
        petAvatarEmoji.translationX = 0f
        petAvatarEmoji.translationY = 0f

        updateLiquidGauges(null)

        btnFeed.isEnabled = false
        btnPlay.isEnabled = false
        btnCheckout.isEnabled = (lastHostIp != null)
        btnCheckin.isEnabled = false
        btnDepositRelay.isEnabled = false
    }

    private fun updateLiquidGauges(mon: Bitmon?) {
        val density = resources.displayMetrics.density
        val maxFillDp = 56f
        val minFillDp = 6f

        fun applyFlask(fillView: View, percent: Int) {
            val clamped = percent.coerceIn(0, 100)
            val fillDp = minFillDp + (maxFillDp - minFillDp) * (clamped / 100f)
            val params = fillView.layoutParams
            params.height = (fillDp * density).toInt()
            fillView.layoutParams = params

            // Desatura / perde cor conforme o líquido esvazia
            val alpha = 0.2f + 0.8f * (clamped / 100f)
            fillView.alpha = alpha
        }

        if (mon == null) {
            applyFlask(flaskHungerFill, 0)
            applyFlask(flaskEnergyFill, 0)
            applyFlask(flaskHappyFill, 0)
            applyFlask(flaskXpFill, 0)
            return
        }

        // Saciamento: se hunger=0, frasco está 100% cheio
        val satiety = (100 - mon.hunger.toInt()).coerceIn(0, 100)
        val energy = mon.energy.toInt().coerceIn(0, 100)
        val happiness = mon.happiness.toInt().coerceIn(0, 100)
        val xpProgress = ((mon.xp.toInt() % 100).coerceAtLeast(10))

        applyFlask(flaskHungerFill, satiety)
        applyFlask(flaskEnergyFill, energy)
        applyFlask(flaskHappyFill, happiness)
        applyFlask(flaskXpFill, xpProgress)
    }

    private fun startHabitatRoamingAnimation() {
        roamAnimatorSet?.cancel()

        val animX = ObjectAnimator.ofFloat(petAvatarEmoji, "translationX", -65f, 65f).apply {
            duration = 3200
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
            interpolator = AccelerateDecelerateInterpolator()
        }

        val animY = ObjectAnimator.ofFloat(petAvatarEmoji, "translationY", -20f, 25f).apply {
            duration = 2400
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
            interpolator = AccelerateDecelerateInterpolator()
        }

        roamAnimatorSet = AnimatorSet().apply {
            playTogether(animX, animY)
            start()
        }
    }

    private fun stopHabitatRoamingAnimation() {
        roamAnimatorSet?.cancel()
        roamAnimatorSet = null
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
        lastHostIp = ip
        lastHostPort = port

        scope.launch {
            val res = BitmonClient.fetchBitmon(ip, port)
            res.onSuccess { mon ->
                txtResults.text = "✅ Conectado ao PC ($ip:$port)!\n\n" +
                        "• Criatura no PC: ${mon.name} (Nível ${mon.level})\n" +
                        "• Status da sala PC: ${if (mon.healthStatus == 3) "📦 Ausente em outra sala" else "🟢 Ativo no PC"}\n\n" +
                        "Clique em 'Trazer PC' para movê-lo para esta sala."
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
                        "Clique em 'Trazer PC' para embarcá-lo."
                if (activeBitmon == null) {
                    btnCheckout.isEnabled = true
                } else {
                    btnCheckin.isEnabled = true
                }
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
                        "Digite o IP do PC no campo acima (ex: 192.168.1.3:8081) e clique em Conectar!"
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
                btnDepositRelay.isEnabled = true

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
                txtResults.text = "❌ Falha ao devolver: ${err.message}"
                Toast.makeText(this@MainActivity, "Falha ao devolver: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    private fun feedActiveBitmon() {
        val mon = activeBitmon ?: run {
            Toast.makeText(this, "Nenhum Bitmon nesta sala", Toast.LENGTH_SHORT).show()
            return
        }

        val newHunger = (mon.hunger - 20).coerceAtLeast(0)
        val newXp = mon.xp + 15
        val newGen = mon.generation + 1
        val updated = mon.copy(
            hunger = newHunger,
            xp = newXp,
            generation = newGen,
            lastCareTimestamp = System.currentTimeMillis() / 1000
        )
        activeBitmon = updated
        BitmonStorage.saveCarrier(filesDir, updated)
        updatePetDisplay()
        Toast.makeText(this, "🍖 Alimentou ${mon.name}! (-20% Fome)", Toast.LENGTH_SHORT).show()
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

    private fun restActiveBitmon() {
        val mon = activeBitmon ?: run {
            Toast.makeText(this, "Nenhum Bitmon nesta sala", Toast.LENGTH_SHORT).show()
            return
        }

        val updated = mon.copy(
            energy = 100,
            xp = mon.xp + 10,
            generation = mon.generation + 1,
            lastCareTimestamp = System.currentTimeMillis() / 1000
        )
        activeBitmon = updated
        BitmonStorage.saveCarrier(filesDir, updated)
        updatePetDisplay()
        Toast.makeText(this, "💤 ${mon.name} descansou e recuperou energia!", Toast.LENGTH_SHORT).show()
    }

    private fun updatePetDisplay() {
        val mon = activeBitmon ?: return
        petNameText.text = mon.name
        petLevelText.text = " • Nível ${mon.level}"
        petHabitatStatusBadge.text = "Gen #${mon.generation} • Ativo"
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
        farmPetAvatar.text = emoji
        farmPetNameBadge.text = "🐾 ${mon.name} • Fazenda"

        updateLiquidGauges(mon)
        startHabitatRoamingAnimation()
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
                txtResults.text = "❌ Falha no resgate da nuvem: ${err.message}"
                Toast.makeText(this@MainActivity, "Erro: ${err.message}", Toast.LENGTH_SHORT).show()
            }
        }
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        if (farmViewLayout.visibility == View.VISIBLE) {
            closeFarmMode()
        } else {
            super.onBackPressed()
        }
    }

    override fun onDestroy() {
        super.onDestroy()
        stopHabitatRoamingAnimation()
        stopFarmRoamingAnimation()
    }
}
