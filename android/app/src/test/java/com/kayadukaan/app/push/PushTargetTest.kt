package com.kayadukaan.app.push

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class PushTargetTest {
    @Test
    fun aNeedPhonePushNamesTheShopAndTheKhata() {
        assertEquals(12L to 7L, PushTarget.needPhone(mapOf("kind" to "need_phone", "shop_id" to "12", "customer_id" to "7")))
    }

    @Test
    fun anyOtherPushIsNotOne() {
        assertNull(PushTarget.needPhone(mapOf("kind" to "summary", "shop_id" to "12", "screen" to "home")))
        assertNull(PushTarget.needPhone(mapOf("kind" to "need_phone", "shop_id" to "12")))
        assertNull(PushTarget.needPhone(mapOf("kind" to "need_phone", "shop_id" to "x", "customer_id" to "7")))
        assertNull(PushTarget.needPhone(mapOf("kind" to "need_phone", "shop_id" to "0", "customer_id" to "7")))
    }

    @Test
    fun theNumbersScreenIsKnown() {
        assertEquals(PushTarget.NUMBERS, PushTarget.screen("numbers"))
        assertNull(PushTarget.screen("settings"))
    }

    @Test
    fun aTappedNotificationNamesItsShop() {
        assertEquals(7L, PushTarget.shop("7"))
        for (bad in listOf(null, "", "0", "-3", "seven")) assertNull(PushTarget.shop(bad))
    }
}
