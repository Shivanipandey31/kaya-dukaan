package com.kayadukaan.app

import android.content.Intent
import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.activity.SystemBarStyle
import androidx.activity.enableEdgeToEdge
import androidx.appcompat.app.AppCompatActivity
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import com.kayadukaan.app.push.Notifications
import com.kayadukaan.app.push.PushTarget
import com.kayadukaan.app.ui.KayaNavHost
import com.kayadukaan.app.ui.theme.KayaTheme

class MainActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen()
        super.onCreate(savedInstanceState)
        val clear = android.graphics.Color.TRANSPARENT
        enableEdgeToEdge(SystemBarStyle.light(clear, clear), SystemBarStyle.light(clear, clear))
        val container = (application as KayaApp).container
        Notifications.createChannels(this)
        container.openFromNotification(intent?.getStringExtra(PushTarget.EXTRA_SCREEN), intent?.getStringExtra(PushTarget.EXTRA_SHOP))
        setContent {
            KayaTheme {
                KayaNavHost(container)
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        (application as KayaApp).container.openFromNotification(intent.getStringExtra(PushTarget.EXTRA_SCREEN), intent.getStringExtra(PushTarget.EXTRA_SHOP))
    }
}
