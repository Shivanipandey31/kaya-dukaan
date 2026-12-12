package com.kayadukaan.app

import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.appcompat.app.AppCompatActivity
import androidx.core.splashscreen.SplashScreen.Companion.installSplashScreen
import com.kayadukaan.app.ui.KayaNavHost
import com.kayadukaan.app.ui.theme.KayaTheme

class MainActivity : AppCompatActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        installSplashScreen()
        super.onCreate(savedInstanceState)
        enableEdgeToEdge()
        val container = (application as KayaApp).container
        setContent {
            KayaTheme {
                KayaNavHost(container)
            }
        }
    }
}
