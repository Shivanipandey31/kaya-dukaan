package com.kayadukaan.app.data.contacts

import org.junit.Assert.assertEquals
import org.junit.Test

class ContactsAccessTest {
    @Test
    fun allowShowsThePopupWhileAndroidStillDoes() {
        assertEquals(AllowAction.Ask, ContactsAccess.action(granted = false, asked = false, rationale = false))
        // One "no": Android says to explain, and still shows the popup.
        assertEquals(AllowAction.Ask, ContactsAccess.action(granted = false, asked = true, rationale = true))
    }

    @Test
    fun deniedTwiceAllowOpensThePhonesSettings() {
        assertEquals(AllowAction.OpenSettings, ContactsAccess.action(granted = false, asked = true, rationale = false))
    }

    @Test
    fun alreadyAllowedAsksNothing() {
        assertEquals(AllowAction.Granted, ContactsAccess.action(granted = true, asked = false, rationale = false))
        assertEquals(AllowAction.Granted, ContactsAccess.action(granted = true, asked = true, rationale = false))
    }
}
