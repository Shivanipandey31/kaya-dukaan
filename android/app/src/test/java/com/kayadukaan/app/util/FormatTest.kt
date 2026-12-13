package com.kayadukaan.app.util

import org.junit.Assert.assertEquals
import org.junit.Test

class FormatTest {
    @Test
    fun initialsTakeTheFirstLetterOfTwoWords() {
        assertEquals("SD", initials("Sunita Devi"))
        assertEquals("RK", initials("  rajesh   kumar singh "))
        assertEquals("M", initials("Mohan"))
        assertEquals("", initials("   "))
    }

    @Test
    fun initialsWorkInIndianScripts() {
        assertEquals("रक", initials("रमेश कुमार"))
        assertEquals("ಸ", initials("ಸುನೀತಾ"))
    }
}
