package com.kayadukaan.app.ui.home

import com.kayadukaan.app.data.api.JsonParsingTest
import com.kayadukaan.app.data.api.KayaJson
import com.kayadukaan.app.data.api.ShopState
import com.kayadukaan.app.util.rupees
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class CardsTest {
    @Test
    fun entryCardFromASavedMessage() {
        val state = KayaJson.decodeFromString(ShopState.serializer(), JsonParsingTest.STATE)
        val card = cardOfMeta(state.messages[1].meta)
        assertEquals(EntryCard("credit", "Ramesh", 260, 260, ""), entryCardOf(card))
        assertEquals(10L, entryIdOf(card!!))
        assertNull(cardOfMeta(state.messages[0].meta))
    }

    @Test
    fun rupeesUseIndianGrouping() {
        assertEquals("₹0", rupees(0))
        assertEquals("₹200", rupees(200))
        assertEquals("₹4,200", rupees(4200))
        assertEquals("₹1,23,456", rupees(123456))
        assertEquals("₹12,34,56,789", rupees(123456789))
        assertEquals("-₹1,140", rupees(-1140))
    }
}
