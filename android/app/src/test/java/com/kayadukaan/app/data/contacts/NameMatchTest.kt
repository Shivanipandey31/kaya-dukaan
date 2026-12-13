package com.kayadukaan.app.data.contacts

import com.kayadukaan.app.data.auth.Phone
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class NameMatchTest {
    private val book = listOf(
        PhoneContact("Ramesh Kumar", "9800000001"),
        PhoneContact("RAMESH  GUPTA", "9800000002"),
        PhoneContact("Suresh Sharma", "9800000004"),
        PhoneContact("Lakshmi Gowda", "9800000006"),
        PhoneContact("Plumber", "9800000007"),
    )

    @Test
    fun devanagariIsReadAsHinglish() {
        assertEquals("ramesh", NameMatch.translit("रमेश"))
        assertEquals("suresh sharmaa", NameMatch.translit("सुरेश शर्मा"))
        assertEquals(NameMatch.words("Lakshmi"), NameMatch.words("लक्ष्मी"))
        assertEquals(NameMatch.words("Sharma"), NameMatch.words("शर्मा"))
    }

    @Test
    fun aHindiScriptKhataMatchesAnEnglishContact() {
        val contact = PhoneContact("Ramesh Milk", "9800000010")
        assertEquals(NameMatch.Pick.One(contact), NameMatch.pick("रमेश", emptyList(), listOf(contact, book[3])))
        assertEquals(NameMatch.Pick.One(book[2]), NameMatch.pick("सुरेश शर्मा", emptyList(), book))
    }

    @Test
    fun honorificsWalaAndTradeWordsDoNotMatter() {
        assertEquals(NameMatch.words("ramesh"), NameMatch.words("  Ramesh   Bhaiya "))
        assertEquals(NameMatch.words("sharma"), NameMatch.words("SHARMA ji"))
        for (h in listOf("ji", "bhaiya", "bhai", "didi", "aunty", "uncle", "sahab")) {
            assertEquals(h, NameMatch.words("Ramesh"), NameMatch.words("Ramesh $h"))
        }
        assertEquals(NameMatch.words("Ramesh Milk"), NameMatch.words("Ramesh doodh wala"))
        assertEquals(NameMatch.words("Ramesh Milk"), NameMatch.words("रमेश दूध वाला"))
        val milk = PhoneContact("Ramesh Milk", "9800000010")
        assertEquals(NameMatch.Pick.One(milk), NameMatch.pick("Ramesh doodh wala", emptyList(), listOf(milk, PhoneContact("Ramesh Sharma", "9800000011"))))
    }

    @Test
    fun oneContactThatFitsIsPickedAlone() {
        val book = listOf(PhoneContact("Pintu Singh Garage", "9800000011"), PhoneContact("Suresh", "9800000012"))
        assertEquals(NameMatch.Pick.One(book[0]), NameMatch.pick("Pintu Singh", emptyList(), book))
        assertEquals(NameMatch.Pick.One(book[0]), NameMatch.pick("Pintu", listOf("pintu bhai"), book))
    }

    @Test
    fun severalThatFitAreAllChoicesNeverOnePicked() {
        val two = listOf(PhoneContact("Ramesh Milk", "9800000010"), PhoneContact("Ramesh Sharma", "9800000011"))
        assertEquals(NameMatch.Pick.Several(two), NameMatch.pick("Ramesh", emptyList(), two))
        val got = NameMatch.pick("Ramesh", emptyList(), book)
        assertEquals(listOf("RAMESH  GUPTA", "Ramesh Kumar"), (got as NameMatch.Pick.Several).contacts.map { it.name })
    }

    @Test
    fun oneContactWithTwoNumbersIsTwoChoices() {
        val home = PhoneContact("Ramesh Milk", "9800000010")
        val work = PhoneContact("Ramesh Milk", "9800000011")
        assertEquals(NameMatch.Pick.Several(listOf(home, work)), NameMatch.pick("Ramesh", emptyList(), listOf(home, work)))
    }

    @Test
    fun aPartFitOrNothingLikeTheNameIsNone() {
        assertEquals(NameMatch.Pick.None, NameMatch.pick("Ramesh Yadav", emptyList(), listOf(PhoneContact("Ramesh Kumar", "9800000001"))))
        assertEquals(NameMatch.Pick.None, NameMatch.pick("Pintu", emptyList(), book))
        assertEquals(NameMatch.Pick.None, NameMatch.pick("Pintu", emptyList(), emptyList()))
    }

    @Test
    fun aliasesFindTheContact() {
        assertEquals(NameMatch.Pick.One(book[2]), NameMatch.pick("Suresh", listOf("sharma ji"), book.drop(2)))
        assertEquals(NameMatch.Pick.One(book[3]), NameMatch.pick("Lakshmi akka", emptyList(), book))
    }

    @Test
    fun numbersAreReadAsTenDigitMobiles() {
        for (raw in listOf("+91 98000 00002", "098000-00002", "9800000002", "+91-98000-00002", "91 98000 00002", "९८०००००००२")) {
            assertEquals(raw, "9800000002", Phone.normalize(raw))
        }
        for (raw in listOf("080 2234 567", "011 2345 6789", "12345", "", "1800 123 4567")) {
            assertNull(raw, Phone.normalize(raw))
        }
    }

    @Test
    fun aMaskedNumberShowsTheEndsOnly() {
        assertEquals("98xxxx02", NameMatch.masked("9800000002"))
        assertTrue(!NameMatch.masked("9812345602").contains("12345"))
    }
}
