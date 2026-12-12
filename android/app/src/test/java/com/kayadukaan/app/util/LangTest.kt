package com.kayadukaan.app.util

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.File
import javax.xml.parsers.DocumentBuilderFactory

class LangTest {
    @Test
    fun readsEveryLanguageTheAppSpeaks() {
        assertEquals(Lang.HI, Lang.fromTag("hi"))
        assertEquals(Lang.KN, Lang.fromTag("kn-IN"))
        assertEquals(Lang.TA, Lang.fromTag("ta_IN"))
        assertEquals(Lang.EN, Lang.fromTag("en-GB"))
        assertEquals(Lang.KN, Lang.fromTag("KN"))
    }

    @Test
    fun anythingElseIsEnglish() {
        for (tag in listOf("te", "mr-IN", "", null, "kannada")) assertEquals(Lang.EN, Lang.fromTag(tag))
    }

    @Test
    fun indianLocaleTags() {
        assertEquals(listOf("hi-IN", "en-IN", "kn-IN", "ta-IN"), Lang.all.map(Lang::tag))
        assertEquals("en-IN", Lang.tag("fr"))
    }

    @Test
    fun everyLanguageHasEveryString() {
        val base = names(File("src/main/res/values/strings.xml"), translatableOnly = true)
        assertTrue(base.size > 50)
        for (lang in Lang.all - Lang.EN) {
            val got = names(File("src/main/res/values-$lang/strings.xml"), translatableOnly = false)
            assertEquals("missing in values-$lang", emptySet<String>(), base - got)
            assertEquals("extra in values-$lang", emptySet<String>(), got - base)
        }
    }

    private fun names(file: File, translatableOnly: Boolean): Set<String> {
        val doc = DocumentBuilderFactory.newInstance().newDocumentBuilder().parse(file)
        val out = mutableSetOf<String>()
        for (tag in listOf("string", "plurals")) {
            val nodes = doc.getElementsByTagName(tag)
            for (i in 0 until nodes.length) {
                val e = nodes.item(i) as org.w3c.dom.Element
                if (translatableOnly && e.getAttribute("translatable") == "false") continue
                out += e.getAttribute("name")
            }
        }
        return out
    }
}
