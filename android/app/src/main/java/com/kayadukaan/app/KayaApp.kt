package com.kayadukaan.app

import android.app.Application

class KayaApp : Application() {
    val container by lazy { AppContainer(this) }
}
