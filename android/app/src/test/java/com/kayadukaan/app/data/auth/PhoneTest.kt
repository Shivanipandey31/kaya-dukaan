package com.kayadukaan.app.data.auth

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class PhoneTest {
    @Test
    fun acceptsTenDigitsStartingSixToNine() {
        for (first in '6'..'9') {
            assertEquals("${first}812345678", Phone.normalize("${first}812345678"))
        }
    }

    @Test
    fun rejectsTenDigitsStartingZeroToFive() {
        for (first in '1'..'5') {
            assertNull(Phone.normalize("${first}812345678"))
        }
    }

    @Test
    fun acceptsCountryCodeAndSpacing() {
        assertEquals("9812345678", Phone.normalize("+91 98123 45678"))
        assertEquals("9812345678", Phone.normalize("919812345678"))
        assertEquals("9812345678", Phone.normalize("+91-98123-45678"))
        assertEquals("9812345678", Phone.normalize("09812345678"))
        assertEquals("9812345678", Phone.normalize("(+91) 98123 45678"))
    }

    @Test
    fun acceptsDevanagariDigits() {
        assertEquals("9812345678", Phone.normalize("९८१२३४५६७८"))
    }

    @Test
    fun rejectsWrongLengthsAndOtherCountries() {
        assertNull(Phone.normalize(""))
        assertNull(Phone.normalize("981234567"))
        assertNull(Phone.normalize("98123456789"))
        assertNull(Phone.normalize("+1 415 555 0100"))
        assertNull(Phone.normalize("+44 7911 123456"))
        assertNull(Phone.normalize("915812345678"))
        assertNull(Phone.normalize("abc"))
    }

    @Test
    fun isValidMatchesNormalize() {
        assertTrue(Phone.isValid("98123 45678"))
        assertFalse(Phone.isValid("12345"))
    }

    @Test
    fun cleanKeepsDigitsSpacesAndOneLeadingPlus() {
        assertEquals("+91 98123", Phone.clean("+91 98-123"))
        assertEquals("9812", Phone.clean("98+12"))
        assertEquals(16, Phone.clean("1".repeat(40)).length)
    }
}
