package org.bitmon.widget

import android.app.PendingIntent
import android.appwidget.AppWidgetManager
import android.appwidget.AppWidgetProvider
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.os.Build
import android.view.View
import android.widget.RemoteViews
import android.widget.Toast
import org.bitmon.MainActivity
import org.bitmon.R
import org.bitmon.core.Bitmon
import org.bitmon.core.BitmonStorage
import org.bitmon.notifications.BitmonAlarmScheduler

class BitmonWidgetProvider : AppWidgetProvider() {

    override fun onUpdate(context: Context, appWidgetManager: AppWidgetManager, appWidgetIds: IntArray) {
        for (appWidgetId in appWidgetIds) {
            updateAppWidget(context, appWidgetManager, appWidgetId)
        }
    }

    override fun onReceive(context: Context, intent: Intent) {
        super.onReceive(context, intent)
        if (intent.action == ACTION_FEED_WIDGET) {
            val mon = BitmonStorage.loadCarrier(context.filesDir)
            if (mon != null) {
                // Alimenta o Bitmon: reduz a fome e concede XP
                val newHunger = (mon.hunger - 15).coerceAtLeast(0)
                val newXp = mon.xp + 5L
                var newLevel = mon.level
                if (newXp >= newLevel * 100L) {
                    newLevel += 1
                }

                val updated = mon.copy(
                    hunger = newHunger,
                    xp = newXp,
                    level = newLevel,
                    happiness = (mon.happiness + 5).coerceAtMost(100),
                    lastCareTimestamp = System.currentTimeMillis() / 1000
                )
                BitmonStorage.saveCarrier(context.filesDir, updated)
                BitmonAlarmScheduler.scheduleNextCareCheck(context)
                updateAllWidgets(context)

                Toast.makeText(context, "🍎 ${mon.name} foi alimentado pelo Widget!", Toast.LENGTH_SHORT).show()
            } else {
                Toast.makeText(context, "Nenhum Bitmon no celular para alimentar.", Toast.LENGTH_SHORT).show()
            }
        }
    }

    companion object {
        const val ACTION_FEED_WIDGET = "org.bitmon.ACTION_FEED_WIDGET"

        fun updateAllWidgets(context: Context) {
            val appWidgetManager = AppWidgetManager.getInstance(context) ?: return
            val thisWidget = ComponentName(context, BitmonWidgetProvider::class.java)
            val appWidgetIds = appWidgetManager.getAppWidgetIds(thisWidget)
            for (id in appWidgetIds) {
                updateAppWidget(context, appWidgetManager, id)
            }
        }

        fun updateAppWidget(context: Context, appWidgetManager: AppWidgetManager, appWidgetId: Int) {
            val views = RemoteViews(context.packageName, R.layout.widget_bitmon)
            val stored = BitmonStorage.loadCarrier(context.filesDir)
            val mon = stored?.simulateTimePassage()
            if (mon != null && mon != stored) {
                BitmonStorage.saveCarrier(context.filesDir, mon)
            }

            val openIntent = Intent(context, MainActivity::class.java).apply {
                flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
            }
            val flags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
            } else {
                PendingIntent.FLAG_UPDATE_CURRENT
            }
            val openPendingIntent = PendingIntent.getActivity(context, 0, openIntent, flags)

            if (mon != null) {
                val satiety = (100 - mon.hunger.toInt()).coerceIn(0, 100)
                val energy = mon.energy.toInt().coerceIn(0, 100)
                val emoji = getSpeciesEmoji(mon.speciesId.toInt())
                val mood = getMoodText(satiety, energy, mon.happiness.toInt())

                views.setTextViewText(R.id.widgetPetAvatar, emoji)
                views.setTextViewText(R.id.widgetPetName, "${mon.name} • Nv. ${mon.level}")
                views.setTextViewText(R.id.widgetPetStats, "Saciado: $satiety% • Energia: $energy%")
                views.setProgressBar(R.id.widgetHungerProgress, 100, satiety, false)
                views.setTextViewText(R.id.widgetMoodBadge, mood)

                // Botão de Alimentação
                val feedIntent = Intent(context, BitmonWidgetProvider::class.java).apply {
                    action = ACTION_FEED_WIDGET
                }
                val feedPendingIntent = PendingIntent.getBroadcast(context, 101, feedIntent, flags)
                views.setOnClickPendingIntent(R.id.widgetBtnFeed, feedPendingIntent)
                views.setViewVisibility(R.id.widgetBtnFeed, View.VISIBLE)

                // Botão Abrir Fazenda
                views.setOnClickPendingIntent(R.id.widgetBtnOpen, openPendingIntent)
                views.setTextViewText(R.id.widgetBtnOpen, "🎮 Fazenda")
            } else {
                // Vazio / Mascote está no PC
                views.setTextViewText(R.id.widgetPetAvatar, "⛺")
                views.setTextViewText(R.id.widgetPetName, "Bitmon no PC")
                views.setTextViewText(R.id.widgetPetStats, "Pasto do celular vazio")
                views.setProgressBar(R.id.widgetHungerProgress, 100, 0, false)
                views.setTextViewText(R.id.widgetMoodBadge, "No PC 🏠")

                views.setViewVisibility(R.id.widgetBtnFeed, View.GONE)
                views.setOnClickPendingIntent(R.id.widgetBtnOpen, openPendingIntent)
                views.setTextViewText(R.id.widgetBtnOpen, "🚀 Abrir App")
            }

            // Clicar no fundo do widget também abre o app
            views.setOnClickPendingIntent(R.id.widgetRoot, openPendingIntent)

            appWidgetManager.updateAppWidget(appWidgetId, views)
        }

        private fun getSpeciesEmoji(id: Int): String {
            return when (id) {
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
                else -> "👾"
            }
        }

        private fun getMoodText(satiety: Int, energy: Int, happy: Int): String {
            return when {
                satiety < 30 -> "Faminto 🍎"
                energy < 25 -> "Cansado 💤"
                happy > 80 -> "Radiante ✨"
                satiety > 70 -> "Feliz 💚"
                else -> "Tranquilo 🌿"
            }
        }
    }
}
