package com.kayadukaan.app.data.contacts

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class NameMatchTest {
    private val book = listOf(
        PhoneContact("Ramesh Kumar", "9800000001"),
        PhoneContact("RAMESH  GUPTA", "9800000002"),
        PhoneContact("रमेश", "9800000003"),
        PhoneContact("Suresh Sharma", "9800000004"),
        PhoneContact("सुरेश शर्मा", "9800000005"),
        PhoneContact("Lakshmi Gowda", "9800000006"),
        PhoneContact("Plumber", "9800000007"),
    )

    @Test
    fun devanagariIsReadAsHinglish() {
        assertEquals("ramesh", NameMatch.translit("रमेश"))
        assertEquals("suresh sharmaa", NameMatch.translit("सुरेश शर्मा"))
        assertEquals("lakshmee", NameMatch.translit("लक्ष्मी"))
        assertEquals(NameMatch.words("Lakshmi"), NameMatch.words("लक्ष्मी"))
        assertEquals(NameMatch.words("Sharma"), NameMatch.words("शर्मा"))
    }

    @Test
    fun caseSpacesAndHonorificsDoNotMatter() {
        assertEquals(NameMatch.words("ramesh"), NameMatch.words("  Ramesh   Bhaiya "))
        assertEquals(NameMatch.words("sharma ji"), NameMatch.words("SHARMA"))
        assertEquals(listOf("ji"), NameMatch.words("Ji"))
    }

    @Test
    fun everySimilarNameIsAChoiceTheBestFirst() {
        val got = NameMatch.suggest("Ramesh", emptyList(), book).map { it.phone }
        assertEquals(listOf("9800000003", "9800000002", "9800000001"), got)
    }

    @Test
    fun theFullNameComesFirstButTheOthersStay() {
        val got = NameMatch.suggest("Ramesh Gupta", emptyList(), book).map { it.name }
        assertEquals("RAMESH  GUPTA", got.first())
        assertTrue("Ramesh Kumar" in got && "रमेश" in got)
    }

    @Test
    fun aliasesFindTheContact() {
        val got = NameMatch.suggest("Suresh Sharma", listOf("sharma ji"), book).map { it.phone }
        assertEquals(setOf("9800000004", "9800000005"), got.take(2).toSet())
        assertTrue("9800000001" !in got)
        assertEquals(listOf("9800000006"), NameMatch.suggest("Lakshmi akka", emptyList(), book).map { it.phone })
    }

    @Test
    fun noLikelyContactSuggestsNothing() {
        assertEquals(emptyList<PhoneContact>(), NameMatch.suggest("Pintu", emptyList(), book))
    }

    @Test
    fun searchFindsNamesAndNumbers() {
        assertEquals(listOf("Plumber"), NameMatch.search("plum", book).map { it.name })
        assertEquals(listOf("9800000005"), NameMatch.search("0005", book).map { it.phone })
        assertEquals(setOf("Suresh Sharma", "सुरेश शर्मा"), NameMatch.search("sharma", book).map { it.name }.toSet())
        assertEquals(book.size, NameMatch.search(" ", book).size)
    }
}
