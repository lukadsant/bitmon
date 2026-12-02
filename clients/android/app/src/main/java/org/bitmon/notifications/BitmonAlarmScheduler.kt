package org.bitmon.notifications

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import org.bitmon.core.Bitmon
import org.bitmon.core.BitmonStorage

object BitmonAlarmScheduler {

    private const val REQUEST_CODE_CARE = 7701

    fun scheduleNextCareCheck(context: Context) {
        val mon = BitmonStorage.loadCarrier(context.filesDir)
        if (mon == null || mon.healthStatus == 3) {
            cancelCareCheck(context)
            return
        }

        // Tempo até Fome >= 80 (fome aumenta +1 a cada 60s)
        val hungerDeficit = 80 - mon.hunger
        val millisToHunger = if (hungerDeficit > 0) {
            hungerDeficit * 60_000L
        } else {
            30 * 60_000L // Já faminto, checa novamente em 30 min (cooldown)
        }

        // Tempo até Energia <= 20 (energia diminui -1 a cada 180s)
        val energySurplus = mon.energy - 20
        val millisToEnergy = if (energySurplus > 0) {
            energySurplus * 180_000L
        } else {
            30 * 60_000L // Já exausto, checa novamente em 30 min
        }

        val delayMillis = minOf(millisToHunger, millisToEnergy).coerceAtLeast(60_000L)
        val triggerAtMillis = System.currentTimeMillis() + delayMillis

        val alarmManager = context.getSystemService(Context.ALARM_SERVICE) as? AlarmManager ?: return
        val intent = Intent(context, BitmonCareAlarmReceiver::class.java)
        val flags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        } else {
            PendingIntent.FLAG_UPDATE_CURRENT
        }
        val pendingIntent = PendingIntent.getBroadcast(context, REQUEST_CODE_CARE, intent, flags)

        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                alarmManager.setAndAllowWhileIdle(AlarmManager.RTC_WAKEUP, triggerAtMillis, pendingIntent)
            } else {
                alarmManager.set(AlarmManager.RTC_WAKEUP, triggerAtMillis, pendingIntent)
            }
        } catch (_: SecurityException) {
            // Em caso de restrição do sistema, fallback suave
        }
    }

    fun cancelCareCheck(context: Context) {
        val alarmManager = context.getSystemService(Context.ALARM_SERVICE) as? AlarmManager ?: return
        val intent = Intent(context, BitmonCareAlarmReceiver::class.java)
        val flags = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        } else {
            PendingIntent.FLAG_UPDATE_CURRENT
        }
        val pendingIntent = PendingIntent.getBroadcast(context, REQUEST_CODE_CARE, intent, flags)
        alarmManager.cancel(pendingIntent)
    }
}
