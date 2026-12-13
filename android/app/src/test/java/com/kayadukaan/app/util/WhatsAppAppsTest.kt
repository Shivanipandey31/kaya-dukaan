package com.kayadukaan.app.util

import org.junit.Assert.assertEquals
import org.junit.Test

class WhatsAppAppsTest {
    @Test
    fun neitherInstalledOpensTheLinkAnywhere() {
        assertEquals(WhatsAppChoice.None, WhatsAppApps.choose(listOf("com.android.chrome")))
    }

    @Test
    fun oneInstalledOpensThatOne() {
        assertEquals(WhatsAppChoice.One("com.whatsapp"), WhatsAppApps.choose(listOf("com.whatsapp")))
        assertEquals(WhatsAppChoice.One("com.whatsapp.w4b"), WhatsAppApps.choose(setOf("com.whatsapp.w4b")))
    }

    @Test
    fun bothInstalledAsksWhichWithWhatsAppFirst() {
        assertEquals(WhatsAppChoice.Pick(listOf("com.whatsapp", "com.whatsapp.w4b")), WhatsAppApps.choose(listOf("com.whatsapp.w4b", "com.whatsapp")))
    }
}
