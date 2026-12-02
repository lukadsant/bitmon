package org.bitmon

import android.animation.AnimatorSet
import android.animation.ObjectAnimator
import android.app.Activity
import android.app.AlertDialog
import android.content.Intent
import android.graphics.Color
import android.graphics.ColorMatrix
import android.graphics.ColorMatrixColorFilter
import android.os.Bundle
import android.util.Base64
import android.view.Gravity
import android.view.View
import android.view.animation.AccelerateDecelerateInterpolator
import android.widget.Button
import android.widget.EditText
import android.widget.ImageView
import android.widget.LinearLayout
import android.widget.ProgressBar
import android.widget.TextView
import android.widget.Toast
import com.google.zxing.integration.android.IntentIntegrator
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.isActive
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.bitmon.core.Bitmon
import org.bitmon.core.BitmonBinary
import org.bitmon.core.BitmonStorage
import org.bitmon.core.DiscoveredNode
import org.bitmon.network.BitmonClient
import org.bitmon.network.LanDiscoveryManager
import org.bitmon.notifications.BitmonAlarmScheduler
import org.bitmon.notifications.BitmonNotificationHelper
import org.bitmon.widget.BitmonWidgetProvider
import android.os.Build
import android.content.pm.PackageManager
import androidx.core.content.ContextCompat
import androidx.core.app.ActivityCompat

class MainActivity : Activity() {

    private val scope = CoroutineScope(Dispatchers.Main + Job())
    private lateinit var discoveryManager: LanDiscoveryManager

    // Screens
    private lateinit var screenHome: View
    private lateinit var screenFarm: View
    private lateinit var screenList: View
    private lateinit var screenProfile: View

    // Dock Navigation (Unified 4 Tabs)
    private lateinit var dockHome: View
    private lateinit var dockFarm: View
    private lateinit var dockCollection: View
    private lateinit var dockProfile: View

    // Collection Screen Views
    private lateinit var collectionItemsContainer: LinearLayout
    private lateinit var listCoinsPill: TextView

    enum class VisualTheme(val key: String, val label: String, val icon: String) {
        MODERN_COLOR("color", "Colorido HD", "🌈"),
        RETRO_BW("retro_bw", "Retro P&B", "🕹️"),
        EMOJI("emoji", "Emojis", "💬")
    }

    private var currentTheme: VisualTheme = VisualTheme.MODERN_COLOR

    // Visual Theme & Sprite Views
    private lateinit var homeCreatureAvatarImage: ImageView
    private lateinit var farmCreatureAvatarImage: ImageView
    private lateinit var homeCampfireImage: ImageView
    private lateinit var btnThemeQuickToggle: Button
    private lateinit var btnThemeColor: Button
    private lateinit var btnThemeRetro: Button
    private lateinit var btnThemeEmoji: Button

    // Home Screen Views
    private lateinit var homeCoinsPill: TextView
    private lateinit var homeAlertBanner: View
    private lateinit var homeAlertIcon: TextView
    private lateinit var homeAlertText: TextView
    private lateinit var homeCreatureContainer: View
    private lateinit var homeCreatureAvatar: TextView
    private lateinit var homeMoodBadge: TextView
    private lateinit var homeCreatureNameTag: TextView
    private lateinit var homeSpeechBubble: TextView

    // Farm Screen Views
    private lateinit var farmCreatureContainer: View
    private lateinit var farmCreatureAvatar: TextView
    private lateinit var farmMoodBadge: TextView
    private lateinit var farmCreatureNameTag: TextView
    private lateinit var farmSpeechBubble: TextView
    private lateinit var farmCoinsPill: TextView
    private lateinit var farmPanelPetName: TextView
    private lateinit var farmPanelPetLevel: TextView
    private lateinit var farmPanelPetMood: TextView
    private lateinit var progFarmHunger: ProgressBar
    private lateinit var txtFarmHungerVal: TextView
    private lateinit var progFarmEnergy: ProgressBar
    private lateinit var txtFarmEnergyVal: TextView
    private lateinit var progFarmHappy: ProgressBar
    private lateinit var txtFarmHappyVal: TextView
    private lateinit var progFarmXp: ProgressBar
    private lateinit var txtFarmXpVal: TextView
    private lateinit var btnActionFeed: Button
    private lateinit var btnActionPlay: Button
    private lateinit var btnActionRest: Button

    // Farm Carousel & Collection Filters
    private lateinit var farmDotIndicator: TextView
    private lateinit var btnFarmPrevPet: Button
    private lateinit var btnFarmNextPet: Button
    private lateinit var btnTabAll: Button
    private lateinit var btnTabNeed: Button

    private var selectedSpeciesIndex: Int = 0
    private var collectionFilter: String = "all"

    // Profile & Network Views
    private lateinit var btnSendBitmon: Button
    private lateinit var btnReceiveBitmon: Button
    private lateinit var txtResults: TextView

    private var activeBitmon: Bitmon? = null
    private var lastHostIp: String? = null
    private var lastHostPort: Int = 8081
    private var coins: Int = 120

    private var homeRoamAnimator: AnimatorSet? = null
    private var farmRoamAnimator: AnimatorSet? = null
    private var lifecycleTickerJob: Job? = null

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContentView(R.layout.activity_main)

        discoveryManager = LanDiscoveryManager(this)

        initViews()
        setupListeners()
        loadPetState()

        // Carrega tema visual persistido
        val prefs = getSharedPreferences("bitmon_prefs", MODE_PRIVATE)
        val savedThemeKey = prefs.getString("bitmon_visual_theme", "color") ?: "color"
        currentTheme = VisualTheme.values().find { it.key == savedThemeKey } ?: VisualTheme.MODERN_COLOR
        applyVisualTheme(currentTheme, notify = false)

        setScreen("home")

        // Inicializa canal de notificações e solicita permissão no Android 13+
        BitmonNotificationHelper.createNotificationChannel(this)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            if (ContextCompat.checkSelfPermission(this, android.Manifest.permission.POST_NOTIFICATIONS)
                != PackageManager.PERMISSION_GRANTED) {
                ActivityCompat.requestPermissions(
                    this,
                    arrayOf(android.Manifest.permission.POST_NOTIFICATIONS),
                    REQUEST_NOTIFICATION_PERMISSION
                )
            }
        }

        // Atualiza Widgets na tela inicial
        BitmonWidgetProvider.updateAllWidgets(this)

        // Inicia escaneamento passivo na rede local (sem popups intrusivos)
        performLanScan(interactive = false)
    }

    private fun initViews() {
        // Screens
        screenHome = findViewById(R.id.screenHome)
        screenFarm = findViewById(R.id.screenFarm)
        screenList = findViewById(R.id.screenList)
        screenProfile = findViewById(R.id.screenProfile)

        // Dock (Unified 4 Tabs)
        dockHome = findViewById(R.id.dockHome)
        dockFarm = findViewById(R.id.dockFarm)
        dockCollection = findViewById(R.id.dockCollection)
        dockProfile = findViewById(R.id.dockProfile)

        // Collection
        collectionItemsContainer = findViewById(R.id.collectionItemsContainer)
        listCoinsPill = findViewById(R.id.listCoinsPill)

        // Home
        homeCoinsPill = findViewById(R.id.homeCoinsPill)
        homeAlertBanner = findViewById(R.id.homeAlertBanner)
        homeAlertIcon = findViewById(R.id.homeAlertIcon)
        homeAlertText = findViewById(R.id.homeAlertText)
        homeCreatureContainer = findViewById(R.id.homeCreatureContainer)
        homeCreatureAvatar = findViewById(R.id.homeCreatureAvatar)
        homeCreatureAvatarImage = findViewById(R.id.homeCreatureAvatarImage)
        homeCampfireImage = findViewById(R.id.homeCampfireImage)
        btnThemeQuickToggle = findViewById(R.id.btnThemeQuickToggle)
        homeMoodBadge = findViewById(R.id.homeMoodBadge)
        homeCreatureNameTag = findViewById(R.id.homeCreatureNameTag)
        homeSpeechBubble = findViewById(R.id.homeSpeechBubble)

        // Farm
        farmCreatureContainer = findViewById(R.id.farmCreatureContainer)
        farmCreatureAvatar = findViewById(R.id.farmCreatureAvatar)
        farmCreatureAvatarImage = findViewById(R.id.farmCreatureAvatarImage)
        farmMoodBadge = findViewById(R.id.farmMoodBadge)
        farmCreatureNameTag = findViewById(R.id.farmCreatureNameTag)
        farmSpeechBubble = findViewById(R.id.farmSpeechBubble)
        farmCoinsPill = findViewById(R.id.farmCoinsPill)
        farmPanelPetName = findViewById(R.id.farmPanelPetName)
        farmPanelPetLevel = findViewById(R.id.farmPanelPetLevel)
        farmPanelPetMood = findViewById(R.id.farmPanelPetMood)
        progFarmHunger = findViewById(R.id.progFarmHunger)
        txtFarmHungerVal = findViewById(R.id.txtFarmHungerVal)
        progFarmEnergy = findViewById(R.id.progFarmEnergy)
        txtFarmEnergyVal = findViewById(R.id.txtFarmEnergyVal)
        progFarmHappy = findViewById(R.id.progFarmHappy)
        txtFarmHappyVal = findViewById(R.id.txtFarmHappyVal)
        progFarmXp = findViewById(R.id.progFarmXp)
        txtFarmXpVal = findViewById(R.id.txtFarmXpVal)
        btnActionFeed = findViewById(R.id.btnActionFeed)
        btnActionPlay = findViewById(R.id.btnActionPlay)
        btnActionRest = findViewById(R.id.btnActionRest)

        farmDotIndicator = findViewById(R.id.farmDotIndicator)
        btnFarmPrevPet = findViewById(R.id.btnFarmPrevPet)
        btnFarmNextPet = findViewById(R.id.btnFarmNextPet)
        btnTabAll = findViewById(R.id.btnTabAll)
        btnTabNeed = findViewById(R.id.btnTabNeed)

        // Profile & Theme Customization
        btnThemeColor = findViewById(R.id.btnThemeColor)
        btnThemeRetro = findViewById(R.id.btnThemeRetro)
        btnThemeEmoji = findViewById(R.id.btnThemeEmoji)
        btnSendBitmon = findViewById(R.id.btnSendBitmon)
        btnReceiveBitmon = findViewById(R.id.btnReceiveBitmon)
        txtResults = findViewById(R.id.txtResults)
    }

    private fun setupListeners() {
        // Unified Bottom Dock Navigation (4 Tabs)
        dockHome.setOnClickListener { setScreen("home") }
        dockFarm.setOnClickListener { setScreen("farm") }
        dockCollection.setOnClickListener { setScreen("list") }
        dockProfile.setOnClickListener { setScreen("profile") }

        // Home Actions
        homeAlertBanner.setOnClickListener { setScreen("farm") }

        // Pasto Livre Interativo
        homeCreatureContainer.setOnClickListener {
            val mon = activeBitmon
            if (mon == null) {
                Toast.makeText(this, "⛺ Pasto vazio. Mascote no PC!", Toast.LENGTH_SHORT).show()
                return@setOnClickListener
            }
            val phrases = listOf(
                "Adorando o pasto livre! 🌿",
                "Olá, Treinador! ✨",
                "Que dia gostoso! 💚",
                "Passeando pelo campo! 🐾",
                "Estou me sentindo ótimo! 🌼"
            )
            sayHome(phrases.random())
            // Salto animado
            homeCreatureContainer.animate()
                .scaleX(1.15f).scaleY(1.15f)
                .setDuration(150)
                .withEndAction {
                    homeCreatureContainer.animate()
                        .scaleX(1.0f).scaleY(1.0f)
                        .setDuration(150)
                        .start()
                }.start()
        }

        // Farm Screen HUD & Actions
        findViewById<View>(R.id.btnFarmBack).setOnClickListener { setScreen("home") }
        farmCreatureContainer.setOnClickListener {
            val mon = activeBitmon
            if (mon == null) {
                Toast.makeText(this, "Nenhum Bitmon no pasto. Traga do PC via QR Code ou Radar!", Toast.LENGTH_SHORT).show()
                return@setOnClickListener
            }
            val newHappy = (mon.happiness + 5).coerceAtMost(100)
            activeBitmon = mon.copy(happiness = newHappy)
            saveActivePet()
            say("Adorou o carinho! 💚")
            updateUI()
        }

        btnFarmPrevPet.setOnClickListener {
            selectedSpeciesIndex = if (selectedSpeciesIndex > 0) selectedSpeciesIndex - 1 else speciesCatalog.size - 1
            updateSpotlightPet()
        }
        btnFarmNextPet.setOnClickListener {
            selectedSpeciesIndex = (selectedSpeciesIndex + 1) % speciesCatalog.size
            updateSpotlightPet()
        }

        btnActionFeed.setOnClickListener { feedActivePet() }
        btnActionPlay.setOnClickListener { playActivePet() }
        btnActionRest.setOnClickListener { restActivePet() }

        // List Screen
        findViewById<View>(R.id.btnListBack).setOnClickListener { setScreen("home") }
        btnTabAll.setOnClickListener {
            collectionFilter = "all"
            btnTabAll.setBackgroundResource(R.drawable.bg_interact_hero_btn)
            btnTabAll.setTextColor(Color.WHITE)
            btnTabNeed.setBackgroundResource(R.drawable.bg_pill_white)
            btnTabNeed.setTextColor(Color.parseColor("#1E293B"))
            populateCollectionScreen()
        }
        btnTabNeed.setOnClickListener {
            collectionFilter = "team"
            btnTabNeed.setBackgroundResource(R.drawable.bg_interact_hero_btn)
            btnTabNeed.setTextColor(Color.WHITE)
            btnTabAll.setBackgroundResource(R.drawable.bg_pill_white)
            btnTabAll.setTextColor(Color.parseColor("#1E293B"))
            populateCollectionScreen()
        }

        // Profile Screen: Enviar e Receber Bitmon & Theme Pickers
        findViewById<View>(R.id.btnProfileBack).setOnClickListener { setScreen("home") }
        btnSendBitmon.setOnClickListener { showSendOptionsDialog() }
        btnReceiveBitmon.setOnClickListener { showReceiveOptionsDialog() }

        // Theme Switchers
        btnThemeQuickToggle.setOnClickListener {
            val nextTheme = when (currentTheme) {
                VisualTheme.MODERN_COLOR -> VisualTheme.RETRO_BW
                VisualTheme.RETRO_BW -> VisualTheme.EMOJI
                VisualTheme.EMOJI -> VisualTheme.MODERN_COLOR
            }
            applyVisualTheme(nextTheme, notify = true)
        }
        btnThemeColor.setOnClickListener { applyVisualTheme(VisualTheme.MODERN_COLOR, notify = true) }
        btnThemeRetro.setOnClickListener { applyVisualTheme(VisualTheme.RETRO_BW, notify = true) }
        btnThemeEmoji.setOnClickListener { applyVisualTheme(VisualTheme.EMOJI, notify = true) }
    }

    private fun applyVisualTheme(theme: VisualTheme, notify: Boolean = true) {
        currentTheme = theme
        val prefs = getSharedPreferences("bitmon_prefs", MODE_PRIVATE)
        prefs.edit().putString("bitmon_visual_theme", theme.key).apply()

        btnThemeQuickToggle.text = "🎨 ${theme.label.split(" ")[0]}"

        // Update Theme selector buttons in screenProfile
        btnThemeColor.setBackgroundResource(if (theme == VisualTheme.MODERN_COLOR) R.drawable.bg_interact_hero_btn else R.drawable.bg_pill_white)
        btnThemeColor.setTextColor(if (theme == VisualTheme.MODERN_COLOR) Color.WHITE else ContextCompat.getColor(this, R.color.tmpl_tx))

        btnThemeRetro.setBackgroundResource(if (theme == VisualTheme.RETRO_BW) R.drawable.bg_interact_hero_btn else R.drawable.bg_pill_white)
        btnThemeRetro.setTextColor(if (theme == VisualTheme.RETRO_BW) Color.WHITE else ContextCompat.getColor(this, R.color.tmpl_tx))

        btnThemeEmoji.setBackgroundResource(if (theme == VisualTheme.EMOJI) R.drawable.bg_interact_hero_btn else R.drawable.bg_pill_white)
        btnThemeEmoji.setTextColor(if (theme == VisualTheme.EMOJI) Color.WHITE else ContextCompat.getColor(this, R.color.tmpl_tx))

        // Background styling
        if (theme == VisualTheme.RETRO_BW) {
            screenHome.setBackgroundResource(R.drawable.bg_camp_retro_bw)
        } else {
            screenHome.setBackgroundResource(R.drawable.bg_camp_woodland)
        }

        // ColorFilter for Retro B&W
        val bwMatrix = ColorMatrix().apply { setSaturation(0f) }
        val bwFilter = ColorMatrixColorFilter(bwMatrix)

        if (theme == VisualTheme.RETRO_BW) {
            homeCampfireImage.colorFilter = bwFilter
            homeCreatureAvatarImage.colorFilter = bwFilter
            farmCreatureAvatarImage.colorFilter = bwFilter
        } else {
            homeCampfireImage.colorFilter = null
            homeCreatureAvatarImage.colorFilter = null
            farmCreatureAvatarImage.colorFilter = null
        }

        updateUI()

        if (notify) {
            Toast.makeText(this, "Tema ativado: ${theme.label}", Toast.LENGTH_SHORT).show()
        }
    }

    private fun setScreen(name: String) {
        screenHome.visibility = if (name == "home") View.VISIBLE else View.GONE
        screenFarm.visibility = if (name == "farm") View.VISIBLE else View.GONE
        screenList.visibility = if (name == "list") View.VISIBLE else View.GONE
        screenProfile.visibility = if (name == "profile") View.VISIBLE else View.GONE

        // Update Dock buttons styling
        dockHome.setBackgroundResource(if (name == "home") R.drawable.bg_dock_btn_on else 0)
        dockFarm.setBackgroundResource(if (name == "farm") R.drawable.bg_dock_btn_on else 0)
        dockCollection.setBackgroundResource(if (name == "list") R.drawable.bg_dock_btn_on else 0)
        dockProfile.setBackgroundResource(if (name == "profile") R.drawable.bg_dock_btn_on else 0)

        if (name == "list") {
            populateCollectionScreen()
        }

        if (name == "home") {
            startHomeRoaming()
            stopFarmRoaming()
        } else if (name == "farm") {
            stopHomeRoaming()
            startFarmRoaming()
        } else {
            stopHomeRoaming()
            stopFarmRoaming()
        }

        updateUI()
    }

    private fun loadPetState() {
        val prefs = getSharedPreferences("bitmon_prefs", MODE_PRIVATE)
        val initialized = prefs.getBoolean("carrier_initialized", false)
        val stored = BitmonStorage.loadCarrier(filesDir)
        if (stored != null) {
            val updated = stored.simulateTimePassage()
            activeBitmon = updated
            if (updated != stored) {
                BitmonStorage.saveCarrier(filesDir, updated)
            }
            if (!initialized) {
                prefs.edit().putBoolean("carrier_initialized", true).apply()
            }
        } else if (!initialized) {
            // Cria um Bitmon inicial padrão apenas na primeira instalação
            activeBitmon = Bitmon(
                speciesId = 1,
                name = "Draco",
                xp = 45L,
                level = 5,
                hunger = 80,
                energy = 70,
                happiness = 90,
                healthStatus = 0,
                branchId = 1,
                generation = 1L,
                birthTimestamp = System.currentTimeMillis() / 1000,
                lastCareTimestamp = System.currentTimeMillis() / 1000,
                genesisDna = ByteArray(32),
                checksum = 0L
            )
            saveActivePet()
            prefs.edit().putBoolean("carrier_initialized", true).apply()
        } else {
            // O Bitmon foi devolvido ao PC ou transferido; carrier permanece vazio
            activeBitmon = null
        }
        activeBitmon?.let { mon ->
            if (mon.hunger >= 80) {
                BitmonNotificationHelper.notifyCareNeeded(this, mon)
            }
        }
        BitmonWidgetProvider.updateAllWidgets(this)
    }

    private fun saveActivePet() {
        val prefs = getSharedPreferences("bitmon_prefs", MODE_PRIVATE)
        prefs.edit().putBoolean("carrier_initialized", true).apply()
        activeBitmon?.let {
            BitmonStorage.saveCarrier(filesDir, it)
            BitmonAlarmScheduler.scheduleNextCareCheck(this)
        }
        BitmonWidgetProvider.updateAllWidgets(this)
    }

    private fun updateUI() {
        val mon = activeBitmon
        if (mon == null) {
            // Pasto / acampamento vazio - Mascote está no PC
            homeCoinsPill.text = "🪙 $coins"
            farmCoinsPill.text = "🪙 $coins"
            listCoinsPill.text = "🪙 $coins"

            homeCreatureAvatar.visibility = View.VISIBLE
            homeCreatureAvatarImage.visibility = View.GONE
            homeCreatureAvatar.text = "⛺"
            homeCreatureNameTag.text = "Acampamento Vazio (No PC)"
            homeMoodBadge.visibility = View.GONE
            homeSpeechBubble.visibility = View.GONE

            homeAlertBanner.setBackgroundResource(R.drawable.bg_alert_ok)
            homeAlertIcon.text = "⛺"
            homeAlertText.text = "Mascote devolvido ao PC. Resgate via Troca!"

            updateSpotlightPet()
            if (screenList.visibility == View.VISIBLE) {
                populateCollectionScreen()
            }
            return
        }

        val satiety = (100 - mon.hunger.toInt()).coerceIn(0, 100)
        val energy = mon.energy.toInt().coerceIn(0, 100)
        val happy = mon.happiness.toInt().coerceIn(0, 100)

        val emoji = getSpeciesEmoji(mon.speciesId.toInt())
        val spec = speciesCatalog.find { it.id == mon.speciesId.toInt() }

        // Coins
        homeCoinsPill.text = "🪙 $coins"
        farmCoinsPill.text = "🪙 $coins"
        listCoinsPill.text = "🪙 $coins"

        // Home Acampamento
        if (currentTheme == VisualTheme.EMOJI) {
            homeCreatureAvatar.visibility = View.VISIBLE
            homeCreatureAvatarImage.visibility = View.GONE
            homeCreatureAvatar.text = emoji
        } else {
            homeCreatureAvatar.visibility = View.GONE
            homeCreatureAvatarImage.visibility = View.VISIBLE
            homeCreatureAvatarImage.setImageResource(spec?.spriteRes ?: R.drawable.sprite_mon_1)
            if (currentTheme == VisualTheme.RETRO_BW) {
                val bwMatrix = ColorMatrix().apply { setSaturation(0f) }
                homeCreatureAvatarImage.colorFilter = ColorMatrixColorFilter(bwMatrix)
            } else {
                homeCreatureAvatarImage.colorFilter = null
            }
        }

        homeCreatureNameTag.text = mon.name
        val mood = getMood(satiety, energy, happy)
        homeMoodBadge.visibility = View.VISIBLE
        homeMoodBadge.text = mood.badge

        // Alert Banner
        if (mood.isWarning) {
            homeAlertBanner.setBackgroundResource(R.drawable.bg_camp_banner)
            homeAlertIcon.text = "⚠️"
            homeAlertText.text = "${mon.name}: ${mood.text.lowercase()}"
        } else {
            homeAlertBanner.setBackgroundResource(R.drawable.bg_camp_banner)
            homeAlertIcon.text = "💚"
            homeAlertText.text = "${mon.name}: descansando no acampamento"
        }

        updateSpotlightPet()

        if (screenList.visibility == View.VISIBLE) {
            populateCollectionScreen()
        }
    }

    private data class Mood(val text: String, val badge: String, val isWarning: Boolean)

    private fun getMood(satiety: Int, energy: Int, happy: Int): Mood {
        return when {
            satiety < 25 -> Mood("Com muita fome", "🍖", true)
            energy < 20 -> Mood("Exausto", "💤", true)
            happy < 30 -> Mood("Triste", "😢", true)
            happy >= 70 -> Mood("Feliz", "💚", false)
            else -> Mood("Tranquilo", "", false)
        }
    }

    data class SpeciesInfo(
        val id: Int,
        val name: String,
        val emoji: String,
        val spriteRes: Int,
        val type: String,
        val elementIcon: String,
        val desc: String,
        val isDiscovered: Boolean = true
    )

    private val speciesCatalog = listOf(
        SpeciesInfo(1, "Draco", "🦎", R.drawable.sprite_mon_1, "Fogo / Réptil", "🔥", "Dragãozinho dócil e veloz das montanhas vulcânicas.", true),
        SpeciesInfo(2, "Sparky", "🐶", R.drawable.sprite_mon_2, "Elétrico / Canino", "⚡", "Leal e cheio de energia eletrizante.", true),
        SpeciesInfo(3, "Luna", "🐱", R.drawable.sprite_mon_3, "Psíquico / Felino", "🔮", "Misteriosa e serena sob o luar.", true),
        SpeciesInfo(4, "Zephyr", "🦅", R.drawable.sprite_mon_4, "Vento / Ave", "🌪️", "Voa alto observando e protegendo o acampamento.", true),
        SpeciesInfo(5, "Shelly", "🐢", R.drawable.sprite_mon_5, "Água / Quelônio", "💧", "Casco ultra resistente e temperamento calmo.", true),
        SpeciesInfo(6, "Bubbles", "🐠", R.drawable.sprite_mon_6, "Água / Aquático", "🌊", "Nadador alegre de águas cristalinas.", true),
        SpeciesInfo(7, "Kiki", "🐵", R.drawable.sprite_mon_7, "Planta / Primata", "🍃", "Adora subir em árvores e colher frutos.", false),
        SpeciesInfo(8, "Slither", "🐍", R.drawable.sprite_mon_8, "Veneno / Serpente", "☠️", "Furtivo e fascinante entre as folhagens.", false),
        SpeciesInfo(9, "Vulpis", "🦊", R.drawable.sprite_mon_9, "Gelo / Raposa", "❄️", "Esperta com pelos macios como neve.", false),
        SpeciesInfo(10, "Ignis", "🐉", R.drawable.sprite_mon_10, "Dragão / Ancião", "👑", "Criatura mítica de imenso poder.", false)
    )

    private fun getSpeciesEmoji(id: Int): String {
        return speciesCatalog.find { it.id == id }?.emoji ?: "👾"
    }

    private fun getSpeciesName(id: Int): String {
        return speciesCatalog.find { it.id == id }?.name ?: "Espécie #$id"
    }

    private fun updateSpotlightPet() {
        val mon = activeBitmon
        val spec = speciesCatalog.getOrNull(selectedSpeciesIndex) ?: speciesCatalog[0]
        val isActive = (mon != null && mon.speciesId.toInt() == spec.id)

        farmDotIndicator.text = "${selectedSpeciesIndex + 1} / ${speciesCatalog.size}"

        if (currentTheme == VisualTheme.EMOJI) {
            farmCreatureAvatar.visibility = View.VISIBLE
            farmCreatureAvatarImage.visibility = View.GONE
            farmCreatureAvatar.text = if (spec.isDiscovered || isActive) spec.emoji else "❓"
        } else {
            farmCreatureAvatar.visibility = View.GONE
            farmCreatureAvatarImage.visibility = View.VISIBLE
            farmCreatureAvatarImage.setImageResource(if (spec.isDiscovered || isActive) spec.spriteRes else R.drawable.sprite_mon_unknown)
            if (currentTheme == VisualTheme.RETRO_BW) {
                val bwMatrix = ColorMatrix().apply { setSaturation(0f) }
                farmCreatureAvatarImage.colorFilter = ColorMatrixColorFilter(bwMatrix)
            } else {
                farmCreatureAvatarImage.colorFilter = null
            }
        }

        if (isActive && mon != null) {
            val satiety = (100 - mon.hunger.toInt()).coerceIn(0, 100)
            val energy = mon.energy.toInt().coerceIn(0, 100)
            val happy = mon.happiness.toInt().coerceIn(0, 100)
            val xp = (mon.xp.toInt() % 100)
            val mood = getMood(satiety, energy, happy)

            farmCreatureNameTag.text = mon.name
            farmMoodBadge.text = mood.badge
            farmMoodBadge.visibility = View.VISIBLE
            farmPanelPetName.text = "${spec.elementIcon} ${mon.name}"
            farmPanelPetLevel.text = "Nv ${mon.level}"
            farmPanelPetMood.text = mood.text

            progFarmHunger.progress = satiety
            txtFarmHungerVal.text = "$satiety"
            progFarmEnergy.progress = energy
            txtFarmEnergyVal.text = "$energy"
            progFarmHappy.progress = happy
            txtFarmHappyVal.text = "$happy"
            progFarmXp.progress = xp
            txtFarmXpVal.text = "$xp/100"
        } else {
            farmCreatureNameTag.text = if (spec.isDiscovered) spec.name else "???"
            farmMoodBadge.text = spec.elementIcon
            farmMoodBadge.visibility = View.VISIBLE
            farmPanelPetName.text = "${spec.elementIcon} ${if (spec.isDiscovered) spec.name else "???"}"
            farmPanelPetLevel.text = if (spec.isDiscovered) "Nv 1" else "Nv --"
            farmPanelPetMood.text = if (spec.isDiscovered) spec.desc else "Espécie não descoberta ainda."

            progFarmHunger.progress = if (spec.isDiscovered) 100 else 0
            txtFarmHungerVal.text = if (spec.isDiscovered) "100" else "--"
            progFarmEnergy.progress = if (spec.isDiscovered) 100 else 0
            txtFarmEnergyVal.text = if (spec.isDiscovered) "100" else "--"
            progFarmHappy.progress = if (spec.isDiscovered) 100 else 0
            txtFarmHappyVal.text = if (spec.isDiscovered) "100" else "--"
            progFarmXp.progress = 0
            txtFarmXpVal.text = "0/100"
        }
    }

    private fun ensureActiveBitmonSelected(): Boolean {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon no celular. Resgate do PC via Troca!", Toast.LENGTH_SHORT).show()
            return false
        }
        val spec = speciesCatalog.getOrNull(selectedSpeciesIndex)
        if (spec == null || spec.id != mon.speciesId.toInt()) {
            val activeIdx = speciesCatalog.indexOfFirst { it.id == mon.speciesId.toInt() }
            if (activeIdx != -1) {
                selectedSpeciesIndex = activeIdx
                updateSpotlightPet()
            }
        }
        return true
    }

    private fun populateCollectionScreen() {
        collectionItemsContainer.removeAllViews()
        val mon = activeBitmon

        val displayedList = if (collectionFilter == "team") {
            speciesCatalog.filter { spec -> mon != null && spec.id == mon.speciesId.toInt() }
        } else {
            speciesCatalog
        }

        if (displayedList.isEmpty()) {
            val emptyMsg = TextView(this).apply {
                text = "Nenhum Bitmon na equipe no momento.\nResgate do computador via Troca!"
                gravity = Gravity.CENTER
                setTextColor(Color.parseColor("#9EA3AE"))
                textSize = 14f
                setPadding(24, 60, 24, 60)
            }
            collectionItemsContainer.addView(emptyMsg)
            return
        }

        val rows = displayedList.chunked(3)
        for (chunk in rows) {
            val rowLayout = LinearLayout(this).apply {
                orientation = LinearLayout.HORIZONTAL
                weightSum = 3f
                val params = LinearLayout.LayoutParams(
                    LinearLayout.LayoutParams.MATCH_PARENT,
                    LinearLayout.LayoutParams.WRAP_CONTENT
                )
                params.setMargins(0, 0, 0, 16)
                layoutParams = params
            }

            for (spec in chunk) {
                val isOwned = (mon != null && mon.speciesId.toInt() == spec.id)
                val isDiscovered = spec.isDiscovered || isOwned

                val card = LinearLayout(this).apply {
                    orientation = LinearLayout.VERTICAL
                    gravity = Gravity.CENTER_HORIZONTAL
                    setBackgroundResource(R.drawable.bg_bitmon_card_slot)
                    setPadding(12, 12, 12, 14)
                    val p = LinearLayout.LayoutParams(0, LinearLayout.LayoutParams.WRAP_CONTENT, 1f)
                    p.setMargins(6, 0, 6, 0)
                    layoutParams = p
                    isClickable = true
                    isFocusable = true
                }

                // Top row inside card: Element Badge (left) & Level pill (right)
                val cardTopRow = LinearLayout(this).apply {
                    orientation = LinearLayout.HORIZONTAL
                    gravity = Gravity.CENTER_VERTICAL
                    val p = LinearLayout.LayoutParams(
                        LinearLayout.LayoutParams.MATCH_PARENT,
                        LinearLayout.LayoutParams.WRAP_CONTENT
                    )
                    p.bottomMargin = 8
                    layoutParams = p
                }

                val elemBadge = TextView(this).apply {
                    text = if (isDiscovered) spec.elementIcon else "❔"
                    textSize = 11f
                }
                cardTopRow.addView(elemBadge)

                val space = View(this).apply {
                    layoutParams = LinearLayout.LayoutParams(0, 1, 1f)
                }
                cardTopRow.addView(space)

                val lvlBadge = TextView(this).apply {
                    text = when {
                        isOwned && mon != null -> "Nv ${mon.level}"
                        isDiscovered -> "Nv 1"
                        else -> "---"
                    }
                    textSize = 9f
                    setTypeface(null, android.graphics.Typeface.BOLD)
                    setTextColor(
                        if (isOwned) Color.parseColor("#7B61FF")
                        else Color.parseColor("#9EA3AE")
                    )
                }
                cardTopRow.addView(lvlBadge)
                card.addView(cardTopRow)

                // Sprite / Avatar in center
                if (currentTheme == VisualTheme.EMOJI) {
                    val sprite = TextView(this).apply {
                        text = if (isDiscovered) spec.emoji else "❓"
                        textSize = 34f
                        gravity = Gravity.CENTER
                        if (!isDiscovered) {
                            alpha = 0.35f
                        }
                    }
                    card.addView(sprite)
                } else {
                    val sprite = ImageView(this).apply {
                        val pxSize = (52 * resources.displayMetrics.density).toInt()
                        layoutParams = LinearLayout.LayoutParams(pxSize, pxSize).apply {
                            gravity = Gravity.CENTER_HORIZONTAL
                            setMargins(0, 4, 0, 4)
                        }
                        scaleType = ImageView.ScaleType.FIT_CENTER
                        setImageResource(if (isDiscovered) spec.spriteRes else R.drawable.sprite_mon_unknown)
                        if (currentTheme == VisualTheme.RETRO_BW) {
                            val bwMatrix = ColorMatrix().apply { setSaturation(0f) }
                            colorFilter = ColorMatrixColorFilter(bwMatrix)
                        } else {
                            colorFilter = null
                        }
                        if (!isDiscovered) {
                            alpha = 0.45f
                        }
                    }
                    card.addView(sprite)
                }

                // Name at bottom
                val name = TextView(this).apply {
                    text = if (isDiscovered) spec.name else "???"
                    textSize = 11f
                    gravity = Gravity.CENTER
                    setTypeface(null, android.graphics.Typeface.BOLD)
                    setTextColor(
                        if (isOwned) Color.parseColor("#7B61FF")
                        else if (isDiscovered) Color.WHITE
                        else Color.parseColor("#72777A")
                    )
                    val p = LinearLayout.LayoutParams(
                        LinearLayout.LayoutParams.WRAP_CONTENT,
                        LinearLayout.LayoutParams.WRAP_CONTENT
                    )
                    p.topMargin = 6
                    layoutParams = p
                }
                card.addView(name)

                // If active on team, show indicator tag
                if (isOwned) {
                    val tag = TextView(this).apply {
                        text = "⭐ Equipe"
                        textSize = 9f
                        setTextColor(Color.parseColor("#FFC107"))
                        setTypeface(null, android.graphics.Typeface.BOLD)
                        gravity = Gravity.CENTER
                    }
                    card.addView(tag)
                }

                card.setOnClickListener {
                    if (!isDiscovered) {
                        Toast.makeText(this@MainActivity, "Espécie não descoberta ainda! Explore para desbloquear.", Toast.LENGTH_SHORT).show()
                    } else {
                        selectedSpeciesIndex = speciesCatalog.indexOf(spec)
                        setScreen("farm")
                        updateSpotlightPet()
                    }
                }

                rowLayout.addView(card)
            }

            // Fill empty slots if row has fewer than 3 items
            val missing = 3 - chunk.size
            for (i in 0 until missing) {
                val dummy = View(this).apply {
                    val p = LinearLayout.LayoutParams(0, 1, 1f)
                    p.setMargins(6, 0, 6, 0)
                    layoutParams = p
                }
                rowLayout.addView(dummy)
            }

            collectionItemsContainer.addView(rowLayout)
        }
    }

    private fun say(text: String) {
        farmSpeechBubble.text = text
        farmSpeechBubble.visibility = View.VISIBLE
        farmSpeechBubble.alpha = 1f
        farmSpeechBubble.animate()
            .alpha(0f)
            .setStartDelay(1800)
            .setDuration(400)
            .withEndAction { farmSpeechBubble.visibility = View.GONE }
            .start()
    }

    private fun sayHome(text: String) {
        homeSpeechBubble.text = text
        homeSpeechBubble.visibility = View.VISIBLE
        homeSpeechBubble.alpha = 1f
        homeSpeechBubble.animate()
            .alpha(0f)
            .setStartDelay(2200)
            .setDuration(400)
            .withEndAction { homeSpeechBubble.visibility = View.GONE }
            .start()
    }

    private fun feedActivePet() {
        if (!ensureActiveBitmonSelected()) return
        val mon = activeBitmon ?: return
        val now = System.currentTimeMillis() / 1000
        val newHunger = (mon.hunger - 20).coerceAtLeast(0)
        val newHappy = (mon.happiness + 5).coerceAtMost(100)
        activeBitmon = mon.copy(
            hunger = newHunger,
            happiness = newHappy,
            lastCareTimestamp = now,
            generation = mon.generation + 1
        )
        saveActivePet()
        say("Nham nham! 🍖")
        updateUI()
    }

    private fun playActivePet() {
        if (!ensureActiveBitmonSelected()) return
        val mon = activeBitmon ?: return
        if (mon.energy < 15) {
            say("Sem energia... 💤")
            return
        }
        val now = System.currentTimeMillis() / 1000
        val newEnergy = (mon.energy - 15).coerceAtLeast(0)
        val newHappy = (mon.happiness + 15).coerceAtMost(100)
        var newXp = mon.xp + 25
        var newLevel = mon.level
        coins += 3

        if (newXp >= 100) {
            newXp -= 100
            newLevel++
            say("Mais forte! 💪 (Nv $newLevel)")
            Toast.makeText(this, "🎉 ${mon.name} subiu para o Nível $newLevel!", Toast.LENGTH_LONG).show()
        } else {
            say("Divertido! ⚽")
        }

        activeBitmon = mon.copy(
            energy = newEnergy,
            happiness = newHappy,
            xp = newXp,
            level = newLevel,
            lastCareTimestamp = now,
            generation = mon.generation + 1
        )
        saveActivePet()
        updateUI()
    }

    private fun restActivePet() {
        if (!ensureActiveBitmonSelected()) return
        val mon = activeBitmon ?: return
        val now = System.currentTimeMillis() / 1000
        activeBitmon = mon.copy(
            energy = 100,
            lastCareTimestamp = now,
            generation = mon.generation + 1
        )
        saveActivePet()
        say("Energia cheia! ⚡")
        updateUI()
    }

    private fun startHomeRoaming() {
        homeRoamAnimator?.cancel()
        val animX = ObjectAnimator.ofFloat(homeCreatureContainer, "translationX", -65f, 65f).apply {
            duration = 4400
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
            interpolator = AccelerateDecelerateInterpolator()
        }
        val animY = ObjectAnimator.ofFloat(homeCreatureAvatar, "translationY", 0f, -10f).apply {
            duration = 950
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
            interpolator = AccelerateDecelerateInterpolator()
        }
        homeRoamAnimator = AnimatorSet().apply {
            playTogether(animX, animY)
            start()
        }
    }

    private fun stopHomeRoaming() {
        homeRoamAnimator?.cancel()
        homeRoamAnimator = null
    }

    private fun startFarmRoaming() {
        farmRoamAnimator?.cancel()
        val animY = ObjectAnimator.ofFloat(farmCreatureAvatar, "translationY", 0f, -12f).apply {
            duration = 1200
            repeatMode = ObjectAnimator.REVERSE
            repeatCount = ObjectAnimator.INFINITE
            interpolator = AccelerateDecelerateInterpolator()
        }
        farmRoamAnimator = AnimatorSet().apply {
            play(animY)
            start()
        }
    }

    private fun stopFarmRoaming() {
        farmRoamAnimator?.cancel()
        farmRoamAnimator = null
    }

    // -------------------------------------------------------------
    // Cloud Relay & LAN Radar Transfer Integrations
    // -------------------------------------------------------------
    // -------------------------------------------------------------
    // Diálogos de Seleção: Enviar Bitmon e Receber Bitmon
    // -------------------------------------------------------------
    private fun showSendOptionsDialog() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon no celular para enviar.", Toast.LENGTH_SHORT).show()
            return
        }

        val options = arrayOf(
            "📷 Exibir QR Code (Checkout Air-Gap)",
            "🏠 Devolver ao PC via Wi-Fi (LAN Check-in)",
            "☁️ Enviar para a Nuvem (Cloud Relay PIN)",
            "📋 Copiar Código do Bitmon (Base64)"
        )

        AlertDialog.Builder(this)
            .setTitle("📤 Enviar ${mon.name}")
            .setItems(options) { _, which ->
                when (which) {
                    0 -> showActiveBitmonQrDialog()
                    1 -> promptReturnToPc()
                    2 -> promptDepositRelay()
                    3 -> copyActiveBitmonBase64()
                }
            }
            .setNegativeButton("Cancelar", null)
            .show()
    }

    private fun showReceiveOptionsDialog() {
        val options = arrayOf(
            "📷 Escanear QR Code com Câmera",
            "📡 Buscar no Radar LAN (Wi-Fi 9999)",
            "☁️ Resgatar da Nuvem (Código PIN)",
            "📋 Colar Código da Área de Transferência",
            "🚀 Transportar do PC por IP (Checkout)"
        )

        AlertDialog.Builder(this)
            .setTitle("📥 Receber Bitmon")
            .setItems(options) { _, which ->
                when (which) {
                    0 -> startQrScan()
                    1 -> performLanScan(interactive = true)
                    2 -> promptClaimRelay()
                    3 -> showPasteCodeDialog()
                    4 -> promptCheckoutByIp()
                }
            }
            .setNegativeButton("Cancelar", null)
            .show()
    }

    private fun promptReturnToPc() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon no celular para devolver.", Toast.LENGTH_SHORT).show()
            return
        }

        val input = EditText(this).apply {
            hint = "IP do PC (ex: 192.168.1.2)"
            setText(lastHostIp ?: "192.168.1.2")
            setPadding(40, 30, 40, 30)
        }

        AlertDialog.Builder(this)
            .setTitle("🏠 Devolver ${mon.name} ao PC")
            .setMessage("Confirme o IP do seu computador na rede local (porta 8081):")
            .setView(input)
            .setPositiveButton("Devolver") { _, _ ->
                val ip = input.text.toString().trim()
                if (ip.isNotEmpty()) {
                    lastHostIp = ip
                    returnToPc(ip, lastHostPort)
                }
            }
            .setNegativeButton("Cancelar", null)
            .show()
    }

    private fun returnToPc(ip: String, port: Int) {
        val mon = activeBitmon ?: return
        txtResults.text = "🏠 Devolvendo ${mon.name} ao PC ($ip:$port)..."
        scope.launch {
            val res = BitmonClient.sendBitmon(ip, port, mon)
            res.onSuccess {
                val monName = mon.name
                BitmonStorage.clearCarrier(filesDir)
                activeBitmon = null
                BitmonWidgetProvider.updateAllWidgets(this@MainActivity)
                BitmonNotificationHelper.notifyTransport(this@MainActivity, "🏠 $monName devolvido ao PC!", "O Bitmon foi devolvido com sucesso ao computador.")
                txtResults.text = "🏠 $monName devolvido com sucesso ao PC!"
                Toast.makeText(this@MainActivity, "🏠 Devolvido ao PC!", Toast.LENGTH_SHORT).show()
                updateUI()
            }.onFailure { err ->
                txtResults.text = "❌ Falha ao devolver: ${err.message}"
                Toast.makeText(this@MainActivity, "Erro ao devolver: ${err.message}", Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun promptDepositRelay() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon para depositar.", Toast.LENGTH_SHORT).show()
            return
        }

        val relayUrl = "http://10.0.2.2:8082"
        txtResults.text = "☁️ Enviando ${mon.name} para a Nuvem..."

        scope.launch {
            val res = BitmonClient.depositToRelay(relayUrl, mon, ttlMin = 10)
            res.onSuccess { drop ->
                BitmonStorage.clearCarrier(filesDir)
                activeBitmon = null
                txtResults.text = "🚀 BITMON DEPOSITADO NA NUVEM!\n• Código de Resgate: ${drop.code}\n• Validade: 10 minutos"

                AlertDialog.Builder(this@MainActivity)
                    .setTitle("☁️ Código de Resgate Gerado")
                    .setMessage("Código: ${drop.code}\n\nDigite este código no PC para resgatar seu Bitmon (válido por 10 minutos).\nO código foi copiado para a Área de Transferência.")
                    .setPositiveButton("Copiar e Fechar") { _, _ ->
                        val clipboard = getSystemService(CLIPBOARD_SERVICE) as? android.content.ClipboardManager
                        val clip = android.content.ClipData.newPlainText("Bitmon PIN", drop.code)
                        clipboard?.setPrimaryClip(clip)
                    }
                    .show()

                updateUI()
            }.onFailure { err ->
                txtResults.text = "❌ Falha no depósito na Nuvem: ${err.message}"
                Toast.makeText(this@MainActivity, "Erro: ${err.message}", Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun promptClaimRelay() {
        val input = EditText(this).apply {
            hint = "Código de 6 dígitos (ex: 834-291)"
            setPadding(40, 30, 40, 30)
            gravity = android.view.Gravity.CENTER
        }

        val clipboard = getSystemService(CLIPBOARD_SERVICE) as? android.content.ClipboardManager
        val clipText = clipboard?.primaryClip?.getItemAt(0)?.text?.toString()?.trim()
        if (!clipText.isNullOrEmpty() && (clipText.length in 6..8)) {
            input.setText(clipText)
        }

        AlertDialog.Builder(this)
            .setTitle("☁️ Resgatar da Nuvem")
            .setMessage("Digite o código PIN de 6 dígitos gerado no PC ou em outro aparelho:")
            .setView(input)
            .setPositiveButton("Resgatar") { _, _ ->
                val code = input.text.toString().trim()
                if (code.isNotEmpty()) {
                    claimBitmonFromRelay(code)
                }
            }
            .setNegativeButton("Cancelar", null)
            .show()
    }

    private fun claimBitmonFromRelay(code: String) {
        val relayUrl = "http://10.0.2.2:8082"
        txtResults.text = "☁️ Resgatando com código '$code'..."

        scope.launch {
            val res = BitmonClient.claimFromRelay(relayUrl, code)
            res.onSuccess { mon ->
                activeBitmon = mon
                saveActivePet()
                txtResults.text = "🎉 RESGATADO COM SUCESSO!\n• ${mon.name} (Nível ${mon.level})"
                Toast.makeText(this@MainActivity, "🎉 ${mon.name} resgatado da nuvem!", Toast.LENGTH_LONG).show()
                updateUI()
            }.onFailure { err ->
                txtResults.text = "❌ Falha no resgate: ${err.message}"
                Toast.makeText(this@MainActivity, "Falha no resgate: ${err.message}", Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun copyActiveBitmonBase64() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon para copiar.", Toast.LENGTH_SHORT).show()
            return
        }
        val bytes = BitmonBinary.pack(mon)
        val b64 = Base64.encodeToString(bytes, Base64.NO_WRAP)
        val clipboard = getSystemService(CLIPBOARD_SERVICE) as? android.content.ClipboardManager
        val clip = android.content.ClipData.newPlainText("Bitmon", b64)
        clipboard?.setPrimaryClip(clip)
        Toast.makeText(this, "📋 Código Base64 de ${mon.name} copiado!", Toast.LENGTH_SHORT).show()
        txtResults.text = "📋 Código Base64 de ${mon.name} copiado para a Área de Transferência."
    }

    private fun performLanScan(interactive: Boolean = false) {
        if (interactive) {
            txtResults.text = "🔍 Escaneando rede local (UDP 9999)..."
        }
        val foundNodes = mutableListOf<DiscoveredNode>()
        scope.launch {
            val localIps = discoveryManager.getLocalIpAddresses()
            val myModel = android.os.Build.MODEL ?: "Android"
            discoveryManager.scan(timeoutMs = 2000) { node ->
                val isSelf = localIps.contains(node.ip) ||
                             node.ip == "127.0.0.1" ||
                             node.ip == "localhost" ||
                             node.nodeId == "Celular ($myModel)" ||
                             node.nodeId.startsWith("Celular")
                if (!isSelf) {
                    foundNodes.add(node)
                    lastHostIp = node.ip
                    lastHostPort = node.httpPort
                    val sb = StringBuilder("✨ Nós Detectados (${foundNodes.size}):\n")
                    for (n in foundNodes) {
                        val petInfo = if (n.bitmons.isNotEmpty()) "Mascote: ${n.bitmons.joinToString()}" else "Sem Mascote (Vazio/No Celular)"
                        sb.append("• ${n.nodeId} (${n.ip}:${n.httpPort}) - $petInfo\n")
                    }
                    txtResults.text = sb.toString()
                }
            }

            if (!interactive) {
                // Modo passivo: apenas mapeia em segundo plano sem incomodar o usuário com popups
                return@launch
            }

            withContext(Dispatchers.Main) {
                if (foundNodes.isEmpty()) {
                    AlertDialog.Builder(this@MainActivity)
                        .setTitle("📡 Radar LAN")
                        .setMessage("Nenhum computador ou nó Bitmon encontrado na rede local.\nCertifique-se de que o Bitmon Desktop está aberto no mesmo Wi-Fi.")
                        .setPositiveButton("OK", null)
                        .show()
                } else {
                    val labels = foundNodes.map { n ->
                        if (n.bitmons.isNotEmpty()) {
                            "💻 ${n.nodeId} (${n.ip})\n    🐾 Mascote: ${n.bitmons.joinToString()}"
                        } else {
                            "💻 ${n.nodeId} (${n.ip})\n    💤 Sem mascotes (Já transferido / Em viagem)"
                        }
                    }.toTypedArray()

                    AlertDialog.Builder(this@MainActivity)
                        .setTitle("📡 Dispositivos Encontrados (${foundNodes.size})")
                        .setItems(labels) { _, which ->
                            val selected = foundNodes[which]
                            if (selected.bitmons.isEmpty()) {
                                AlertDialog.Builder(this@MainActivity)
                                    .setTitle("💤 Nenhum Bitmon Disponível")
                                    .setMessage("${selected.nodeId} está conectado na rede, mas não possui nenhum Bitmon disponível para transporte no momento (o mascote já está no celular ou em viagem).")
                                    .setPositiveButton("OK", null)
                                    .show()
                            } else {
                                val petName = selected.bitmons.first()
                                AlertDialog.Builder(this@MainActivity)
                                    .setTitle("🚀 Transportar Mascote")
                                    .setMessage("Encontrado: ${selected.nodeId} (${selected.ip}:${selected.httpPort})\n\nDeseja transportar [$petName] para o seu celular agora?")
                                    .setPositiveButton("Sim, Transportar") { _, _ ->
                                        relocateToPhone(selected.ip, selected.httpPort)
                                    }
                                    .setNegativeButton("Cancelar", null)
                                    .show()
                            }
                        }
                        .setNegativeButton("Fechar", null)
                        .show()
                }
            }
        }
    }

    private fun promptCheckoutByIp() {
        val input = EditText(this).apply {
            hint = "IP do PC (ex: 192.168.1.2:8081)"
            setText(lastHostIp?.let { "$it:$lastHostPort" } ?: "192.168.1.2:8081")
            setPadding(40, 30, 40, 30)
        }

        AlertDialog.Builder(this)
            .setTitle("🚀 Transportar do PC")
            .setMessage("Informe o IP do PC para buscar a criatura ativa (porta 8081):")
            .setView(input)
            .setPositiveButton("Conectar e Trazer") { _, _ ->
                val raw = input.text.toString().trim()
                val parts = raw.split(":")
                val ip = parts.firstOrNull()?.trim()
                val port = parts.getOrNull(1)?.toIntOrNull() ?: lastHostPort
                if (!ip.isNullOrEmpty()) {
                    lastHostIp = ip
                    lastHostPort = port
                    relocateToPhone(ip, port)
                }
            }
            .setNegativeButton("Cancelar", null)
            .show()
    }

    private fun relocateToPhone(ip: String, port: Int) {
        txtResults.text = "🚀 Transportando do PC ($ip:$port)..."
        scope.launch {
            val res = BitmonClient.checkoutBitmon(ip, port)
            res.onSuccess { mon ->
                activeBitmon = mon
                saveActivePet()
                BitmonNotificationHelper.notifyTransport(this@MainActivity, "🚀 ${mon.name} transportado!", "Criatura recebida com sucesso no celular.")
                txtResults.text = "🎒 ${mon.name} transportado para o celular com sucesso!"
                Toast.makeText(this@MainActivity, "🚀 ${mon.name} transportado!", Toast.LENGTH_SHORT).show()
                updateUI()
            }.onFailure { err ->
                txtResults.text = "❌ Falha: ${err.message}"
                Toast.makeText(this@MainActivity, "Falha no transporte: ${err.message}", Toast.LENGTH_LONG).show()
            }
        }
    }

    companion object {
        private const val REQUEST_CAMERA_PERMISSION = 101
        private const val REQUEST_NOTIFICATION_PERMISSION = 102
    }

    private fun startQrScan() {
        if (androidx.core.content.ContextCompat.checkSelfPermission(this, android.Manifest.permission.CAMERA)
            != android.content.pm.PackageManager.PERMISSION_GRANTED) {
            androidx.core.app.ActivityCompat.requestPermissions(
                this,
                arrayOf(android.Manifest.permission.CAMERA),
                REQUEST_CAMERA_PERMISSION
            )
            return
        }

        try {
            val integrator = IntentIntegrator(this)
            integrator.setDesiredBarcodeFormats(IntentIntegrator.QR_CODE)
            integrator.setPrompt("Aponte a câmera para o QR Code na tela do computador")
            integrator.setCameraId(0)
            integrator.setBeepEnabled(true)
            integrator.setBarcodeImageEnabled(false)
            integrator.setOrientationLocked(false)
            integrator.initiateScan()
        } catch (t: Throwable) {
            Toast.makeText(this, "Erro ao iniciar câmera: ${t.message}", Toast.LENGTH_LONG).show()
        }
    }

    override fun onRequestPermissionsResult(requestCode: Int, permissions: Array<out String>, grantResults: IntArray) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == REQUEST_CAMERA_PERMISSION) {
            if (grantResults.isNotEmpty() && grantResults[0] == android.content.pm.PackageManager.PERMISSION_GRANTED) {
                startQrScan()
            } else {
                Toast.makeText(this, "Permissão de câmera necessária. Você também pode colar o código.", Toast.LENGTH_LONG).show()
            }
        }
    }

    private fun showActiveBitmonQrDialog() {
        val mon = activeBitmon
        if (mon == null) {
            Toast.makeText(this, "Nenhum Bitmon no celular para gerar QR Code.", Toast.LENGTH_SHORT).show()
            return
        }

        try {
            val bytes = BitmonBinary.pack(mon)
            val b64 = Base64.encodeToString(bytes, Base64.NO_WRAP)
            val encoder = com.journeyapps.barcodescanner.BarcodeEncoder()
            val bitmap = encoder.encodeBitmap(b64, com.google.zxing.BarcodeFormat.QR_CODE, 600, 600)

            val layout = android.widget.LinearLayout(this).apply {
                orientation = android.widget.LinearLayout.VERTICAL
                setPadding(40, 20, 40, 20)
                gravity = android.view.Gravity.CENTER_HORIZONTAL
            }

            val img = android.widget.ImageView(this).apply {
                setImageBitmap(bitmap)
                layoutParams = android.widget.LinearLayout.LayoutParams(550, 550)
            }
            layout.addView(img)

            val tip = TextView(this).apply {
                text = "Aponte a câmera do PC ou de outro aparelho para resgatar ${mon.name}.\nApós transferir, você pode liberar o espaço no celular."
                textSize = 12f
                setTextColor(android.graphics.Color.DKGRAY)
                gravity = android.view.Gravity.CENTER
                setPadding(0, 16, 0, 0)
            }
            layout.addView(tip)

            android.app.AlertDialog.Builder(this)
                .setTitle("📡 QR Code de ${mon.name}")
                .setView(layout)
                .setPositiveButton("Copiar Código") { _, _ ->
                    val clipboard = getSystemService(CLIPBOARD_SERVICE) as? android.content.ClipboardManager
                    val clip = android.content.ClipData.newPlainText("Bitmon", b64)
                    clipboard?.setPrimaryClip(clip)
                    Toast.makeText(this, "Código copiado para a área de transferência!", Toast.LENGTH_SHORT).show()
                }
                .setNeutralButton("Liberar Celular (Devolvido)") { _, _ ->
                    BitmonStorage.clearCarrier(filesDir)
                    activeBitmon = null
                    Toast.makeText(this, "🏠 ${mon.name} liberado do celular!", Toast.LENGTH_SHORT).show()
                    updateUI()
                }
                .setNegativeButton("Fechar", null)
                .show()
        } catch (e: Exception) {
            Toast.makeText(this, "Erro ao gerar QR Code: ${e.message}", Toast.LENGTH_SHORT).show()
        }
    }

    private fun showPasteCodeDialog() {
        val input = EditText(this).apply {
            hint = "Cole aqui o código Base64 do Bitmon"
            setPadding(40, 30, 40, 30)
        }

        val clipboard = getSystemService(CLIPBOARD_SERVICE) as? android.content.ClipboardManager
        val clipText = clipboard?.primaryClip?.getItemAt(0)?.text?.toString()?.trim()
        if (!clipText.isNullOrEmpty() && (clipText.length in 80..130 || clipText.startsWith("bitmon"))) {
            input.setText(clipText)
        }

        android.app.AlertDialog.Builder(this)
            .setTitle("📋 Colar Código do Bitmon")
            .setMessage("Cole o código gerado no PC ou em outro aparelho:")
            .setView(input)
            .setPositiveButton("Importar") { _, _ ->
                val code = input.text.toString().trim()
                if (code.isNotEmpty()) {
                    handleScannedCode(code)
                } else {
                    Toast.makeText(this, "Nenhum código informado.", Toast.LENGTH_SHORT).show()
                }
            }
            .setNegativeButton("Cancelar", null)
            .show()
    }

    @Deprecated("Deprecated in Java")
    override fun onActivityResult(requestCode: Int, resultCode: Int, data: Intent?) {
        val result = IntentIntegrator.parseActivityResult(requestCode, resultCode, data)
        if (result != null) {
            if (result.contents != null) {
                val raw = result.contents.trim()
                handleScannedCode(raw)
            } else {
                Toast.makeText(this, "Escaneamento de QR Code cancelado.", Toast.LENGTH_SHORT).show()
            }
        } else {
            super.onActivityResult(requestCode, resultCode, data)
        }
    }

    private fun handleScannedCode(raw: String) {
        try {
            var b64 = raw
            if (b64.startsWith("bitmon://")) {
                b64 = b64.removePrefix("bitmon://")
            }
            if (b64.startsWith("bitmon:")) {
                b64 = b64.removePrefix("bitmon:")
            }
            val bytes = Base64.decode(b64, Base64.DEFAULT)
            if (bytes.size != 64) {
                Toast.makeText(this, "QR Code inválido: esperado 64 bytes (recebido ${bytes.size})", Toast.LENGTH_LONG).show()
                return
            }
            val mon = BitmonBinary.unpack(bytes)
            activeBitmon = mon
            saveActivePet()
            updateUI()
            setScreen("farm")
            Toast.makeText(this, "🎉 Bitmon [${mon.name}] resgatado via QR Code!", Toast.LENGTH_LONG).show()
            say("Cheguei via QR Code! 📷✨")
        } catch (e: Exception) {
            Toast.makeText(this, "Erro ao decodificar QR Code: ${e.message}", Toast.LENGTH_LONG).show()
        }
    }

    @Deprecated("Deprecated in Java")
    override fun onBackPressed() {
        if (screenFarm.visibility == View.VISIBLE || screenList.visibility == View.VISIBLE || screenProfile.visibility == View.VISIBLE) {
            setScreen("home")
        } else {
            super.onBackPressed()
        }
    }

    private fun startLifecycleTicker() {
        stopLifecycleTicker()
        lifecycleTickerJob = scope.launch(Dispatchers.Main) {
            while (isActive) {
                delay(15_000)
                val mon = activeBitmon ?: continue
                val updated = mon.simulateTimePassage()
                if (updated != mon) {
                    activeBitmon = updated
                    saveActivePet()
                    updateUI()
                    if (updated.hunger >= 80 || updated.energy <= 20) {
                        BitmonNotificationHelper.checkAndNotifyCare(this@MainActivity, updated)
                    }
                }
            }
        }
    }

    private fun stopLifecycleTicker() {
        lifecycleTickerJob?.cancel()
        lifecycleTickerJob = null
    }

    override fun onResume() {
        super.onResume()
        activeBitmon?.let { mon ->
            val updated = mon.simulateTimePassage()
            if (updated != mon) {
                activeBitmon = updated
                saveActivePet()
                updateUI()
            }
        }
        startLifecycleTicker()
        discoveryManager.startBeacon(
            scope = scope,
            getActiveBitmon = { activeBitmon },
            onCheckoutByRemote = {
                val monName = activeBitmon?.name ?: "Mascote"
                BitmonStorage.clearCarrier(filesDir)
                BitmonAlarmScheduler.cancelCareCheck(this)
                activeBitmon = null
                updateUI()
                BitmonWidgetProvider.updateAllWidgets(this)
                BitmonNotificationHelper.notifyTransport(this, "🏠 $monName foi para o PC!", "O Bitmon foi transportado para o computador via Rede Local.")
                Toast.makeText(this, "🎒 $monName foi transportado para o PC!", Toast.LENGTH_LONG).show()
                txtResults.text = "🎒 $monName transportado para o PC via Rede Local."
            },
            onBitmonReceived = { mon ->
                activeBitmon = mon
                saveActivePet()
                updateUI()
                BitmonNotificationHelper.notifyTransport(this, "🎉 ${mon.name} chegou!", "Recebido com sucesso do PC via Rede Local.")
                Toast.makeText(this, "🎉 ${mon.name} recebido via Rede Local!", Toast.LENGTH_LONG).show()
                txtResults.text = "🎉 ${mon.name} recebido do PC via Rede Local!"
                say("Cheguei via Wi-Fi! 📡✨")
            }
        )
    }

    override fun onPause() {
        super.onPause()
        stopLifecycleTicker()
        discoveryManager.stopBeacon()
    }

    override fun onDestroy() {
        super.onDestroy()
        stopLifecycleTicker()
        discoveryManager.stopBeacon()
        stopHomeRoaming()
        stopFarmRoaming()
    }
}
