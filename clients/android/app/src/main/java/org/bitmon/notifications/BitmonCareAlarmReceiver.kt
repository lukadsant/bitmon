package org.bitmon.notifications

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import org.bitmon.core.BitmonStorage
import org.bitmon.widget.BitmonWidgetProvider

class BitmonCareAlarmReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        val stored = BitmonStorage.loadCarrier(context.filesDir) ?: return
        if (stored.healthStatus == 3) {
            return
        }

        val updated = stored.simulateTimePassage()
        if (updated != stored) {
            BitmonStorage.saveCarrier(context.filesDir, updated)
        }

        // Atualiza Widgets na tela inicial
        BitmonWidgetProvider.updateAllWidgets(context)

        // Verifica e dispara notificações caso necessário
        BitmonNotificationHelper.checkAndNotifyCare(context, updated)

        // Reagenda o próximo alarme
        BitmonAlarmScheduler.scheduleNextCareCheck(context)
    }
}
