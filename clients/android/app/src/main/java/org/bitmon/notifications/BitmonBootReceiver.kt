package org.bitmon.notifications

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import org.bitmon.core.BitmonStorage

class BitmonBootReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent) {
        if (intent.action == Intent.ACTION_BOOT_COMPLETED) {
            val stored = BitmonStorage.loadCarrier(context.filesDir)
            if (stored != null && stored.healthStatus != 3) {
                val updated = stored.simulateTimePassage()
                if (updated != stored) {
                    BitmonStorage.saveCarrier(context.filesDir, updated)
                }
                BitmonAlarmScheduler.scheduleNextCareCheck(context)
            }
        }
    }
}
