package org.bitmon.notifications

import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import org.bitmon.MainActivity
import org.bitmon.core.Bitmon
import org.bitmon.widget.BitmonWidgetProvider

object BitmonNotificationHelper {

    private const val CHANNEL_ID = "bitmon_status_channel"
    private const val CHANNEL_NAME = "Notificações do Bitmon"
    private const val CHANNEL_DESC = "Alertas de cuidados e transferências do seu mascote"

    const val NOTIF_ID_TRANSPORT = 1001
    const val NOTIF_ID_HUNGER = 1002
    const val NOTIF_ID_ENERGY = 1003

    private const val PREFS_NOTIF = "bitmon_notif_prefs"
    private const val KEY_LAST_HUNGER_NOTIF = "last_hunger_notif_ts"
    private const val KEY_LAST_ENERGY_NOTIF = "last_energy_notif_ts"
    private const val COOLDOWN_SECONDS = 30 * 60 // 30 minutos

    fun createNotificationChannel(context: Context) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val importance = NotificationManager.IMPORTANCE_DEFAULT
            val channel = NotificationChannel(CHANNEL_ID, CHANNEL_NAME, importance).apply {
                description = CHANNEL_DESC
                enableVibration(true)
            }
            val manager = context.getSystemService(Context.NOTIFICATION_SERVICE) as? NotificationManager
            manager?.createNotificationChannel(channel)
        }
    }

    private fun getOpenAppPendingIntent(context: Context): PendingIntent {
        val intent = Intent(context, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_CLEAR_TOP
        }
        val flags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        } else {
            PendingIntent.FLAG_UPDATE_CURRENT
        }
        return PendingIntent.getActivity(context, 0, intent, flags)
    }

    private fun getFeedActionPendingIntent(context: Context): PendingIntent {
        val feedIntent = Intent(context, BitmonWidgetProvider::class.java).apply {
            action = BitmonWidgetProvider.ACTION_FEED_WIDGET
        }
        val flags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        } else {
            PendingIntent.FLAG_UPDATE_CURRENT
        }
        return PendingIntent.getBroadcast(context, 201, feedIntent, flags)
    }

    fun notifyTransport(context: Context, title: String, message: String) {
        createNotificationChannel(context)

        val pendingIntent = getOpenAppPendingIntent(context)
        val notif = NotificationCompat.Builder(context, CHANNEL_ID)
            .setSmallIcon(android.R.drawable.ic_dialog_info)
            .setContentTitle(title)
            .setContentText(message)
            .setStyle(NotificationCompat.BigTextStyle().bigText(message))
            .setPriority(NotificationCompat.PRIORITY_DEFAULT)
            .setAutoCancel(true)
            .setContentIntent(pendingIntent)
            .build()

        try {
            NotificationManagerCompat.from(context).notify(NOTIF_ID_TRANSPORT, notif)
        } catch (_: SecurityException) {
            // Permissão POST_NOTIFICATIONS não concedida
        }
    }

    fun checkAndNotifyCare(context: Context, mon: Bitmon) {
        createNotificationChannel(context)
        val prefs = context.getSharedPreferences(PREFS_NOTIF, Context.MODE_PRIVATE)
        val now = System.currentTimeMillis() / 1000

        // 1. Verificação de Fome (Hunger >= 80)
        if (mon.hunger >= 80) {
            val lastHunger = prefs.getLong(KEY_LAST_HUNGER_NOTIF, 0L)
            if (now - lastHunger >= COOLDOWN_SECONDS) {
                notifyHunger(context, mon)
                prefs.edit().putLong(KEY_LAST_HUNGER_NOTIF, now).apply()
            }
        } else {
            // Reset do cooldown quando o mascote é alimentado
            if (prefs.contains(KEY_LAST_HUNGER_NOTIF)) {
                prefs.edit().remove(KEY_LAST_HUNGER_NOTIF).apply()
            }
        }

        // 2. Verificação de Cansaço (Energy <= 20)
        if (mon.energy <= 20) {
            val lastEnergy = prefs.getLong(KEY_LAST_ENERGY_NOTIF, 0L)
            if (now - lastEnergy >= COOLDOWN_SECONDS) {
                notifyEnergy(context, mon)
                prefs.edit().putLong(KEY_LAST_ENERGY_NOTIF, now).apply()
            }
        } else {
            // Reset do cooldown quando o mascote descansa
            if (prefs.contains(KEY_LAST_ENERGY_NOTIF)) {
                prefs.edit().remove(KEY_LAST_ENERGY_NOTIF).apply()
            }
        }
    }

    fun notifyCareNeeded(context: Context, mon: Bitmon) {
        checkAndNotifyCare(context, mon)
    }

    private fun notifyHunger(context: Context, mon: Bitmon) {
        val title = "🍎 ${mon.name} está com fome!"
        val msg = "Seu mascote está faminto (${100 - mon.hunger}% saciado). Alimente-o agora para mantê-lo saudável."
        val openIntent = getOpenAppPendingIntent(context)
        val feedIntent = getFeedActionPendingIntent(context)

        val notif = NotificationCompat.Builder(context, CHANNEL_ID)
            .setSmallIcon(android.R.drawable.ic_dialog_alert)
            .setContentTitle(title)
            .setContentText(msg)
            .setStyle(NotificationCompat.BigTextStyle().bigText(msg))
            .setPriority(NotificationCompat.PRIORITY_HIGH)
            .setAutoCancel(true)
            .setContentIntent(openIntent)
            .addAction(android.R.drawable.ic_input_add, "Alimentar 🍎", feedIntent)
            .build()

        try {
            NotificationManagerCompat.from(context).notify(NOTIF_ID_HUNGER, notif)
        } catch (_: SecurityException) {
            // Permissão POST_NOTIFICATIONS não concedida
        }
    }

    private fun notifyEnergy(context: Context, mon: Bitmon) {
        val title = "💤 ${mon.name} precisa descansar!"
        val msg = "A energia de ${mon.name} está muito baixa (${mon.energy}%). Deixe-o descansar para recuperar forças."
        val openIntent = getOpenAppPendingIntent(context)

        val notif = NotificationCompat.Builder(context, CHANNEL_ID)
            .setSmallIcon(android.R.drawable.ic_dialog_info)
            .setContentTitle(title)
            .setContentText(msg)
            .setStyle(NotificationCompat.BigTextStyle().bigText(msg))
            .setPriority(NotificationCompat.PRIORITY_DEFAULT)
            .setAutoCancel(true)
            .setContentIntent(openIntent)
            .build()

        try {
            NotificationManagerCompat.from(context).notify(NOTIF_ID_ENERGY, notif)
        } catch (_: SecurityException) {
            // Permissão POST_NOTIFICATIONS não concedida
        }
    }
}
