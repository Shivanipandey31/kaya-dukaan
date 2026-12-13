package com.kayadukaan.app.data.contacts

/**
 * Finds which phone contacts may be a shop's customer. Khata names are mostly Hinglish ("Ramesh
 * bhaiya") and phone books mix Latin and Devanagari ("रमेश"), so both sides are written in Latin
 * letters, honorifics are dropped, and words are compared by sound: case, spaces, doubled letters,
 * long vowels and an "h" after a consonant do not matter.
 */
object NameMatch {
    private val honorifics = setOf(
        "ji", "bhai", "bhaiya", "bhaiyya", "didi", "di", "behen", "bhabhi", "aunty", "anty", "uncle", "akka", "anna",
        "amma", "appa", "sir", "madam", "mam", "seth", "sethji", "chacha", "chachi", "kaka", "kaki", "mama", "mami",
        "dada", "dadi", "nana", "nani", "babu", "saab", "sahab", "shri", "shree", "smt", "mr", "mrs", "ms",
    )

    /** The words of [name] by sound, without honorifics. */
    fun words(name: String): List<String> {
        val latin = translit(name.lowercase())
        val all = latin.split(Regex("[^a-z0-9]+")).filter { it.isNotEmpty() }
        val kept = all.filter { it !in honorifics }.ifEmpty { all }
        return kept.map(::sound).filter { it.isNotEmpty() }
    }

    /** How well [contact] fits a customer called [name] or any of [aliases]: 0 is not at all. */
    fun score(name: String, aliases: List<String>, contact: String): Int {
        val theirs = words(contact)
        if (theirs.isEmpty()) return 0
        return (listOf(name) + aliases).maxOf { score(words(it), theirs) }
    }

    private fun score(ours: List<String>, theirs: List<String>): Int {
        if (ours.isEmpty()) return 0
        if (ours == theirs) return 100
        fun fits(w: String) = theirs.any { it == w || (w.length >= 3 && it.length >= 3 && (it.startsWith(w) || w.startsWith(it))) }
        val fit = ours.count(::fits)
        return when {
            fit == ours.size && ours.size > 1 -> 90
            fit == ours.size -> if (theirs.size == 1) 85 else 70
            fits(ours.first()) -> 50
            fit > 0 -> 30
            ours.joinToString("").let { o -> o.length >= 4 && theirs.joinToString("").contains(o) } -> 20
            else -> 0
        }
    }

    /**
     * Every contact that may be this customer, the likeliest first. Similar names ("Ramesh Kumar",
     * "Ramesh Gupta") all stay, each its own choice: none is ever picked for the owner.
     */
    fun suggest(name: String, aliases: List<String>, contacts: List<PhoneContact>, limit: Int = Int.MAX_VALUE): List<PhoneContact> =
        contacts.map { it to score(name, aliases, it.name) }
            .filter { it.second > 0 }
            .sortedWith(compareByDescending<Pair<PhoneContact, Int>> { it.second }.thenBy { it.first.name.lowercase() })
            .take(limit)
            .map { it.first }

    /** What the phone book says about a name: one likely contact, several, or none. */
    sealed interface Pick {
        data class One(val contact: PhoneContact) : Pick
        data class Several(val contacts: List<PhoneContact>) : Pick
        data object None : Pick
    }

    /** A score from which a contact counts as this customer by itself: every word of the name fits. */
    const val GOOD = 70

    /**
     * One when exactly one contact fits the whole name, so the app can propose it without a list
     * (Kaya still asks the owner, naming the contact). Several when more fit, or only partly, best
     * first. None when nothing looks like the name.
     */
    fun pick(name: String, aliases: List<String>, contacts: List<PhoneContact>): Pick {
        val scored = contacts.map { it to score(name, aliases, it.name) }
            .filter { it.second > 0 }
            .sortedWith(compareByDescending<Pair<PhoneContact, Int>> { it.second }.thenBy { it.first.name.lowercase() })
        val good = scored.filter { it.second >= GOOD }
        return when {
            good.size == 1 -> Pick.One(good.single().first)
            scored.isNotEmpty() -> Pick.Several(scored.map { it.first })
            else -> Pick.None
        }
    }

    /** Contacts whose name or number holds what was typed. */
    fun search(query: String, contacts: List<PhoneContact>, limit: Int = 50): List<PhoneContact> {
        val q = query.trim()
        if (q.isEmpty()) return contacts.take(limit)
        val digits = q.filter { it.isDigit() }
        val sounds = words(q).joinToString("")
        val plain = q.lowercase().replace(" ", "")
        return contacts.filter { c ->
            (digits.length >= 3 && c.phone.contains(digits)) ||
                (sounds.isNotEmpty() && words(c.name).joinToString("").contains(sounds)) ||
                c.name.lowercase().replace(" ", "").contains(plain)
        }.take(limit)
    }

    /** A word as it sounds: "Sharmaa", "sharma" and "Sarma" are the same. */
    fun sound(word: String): String {
        var w = word.replace("ph", "f").replace("w", "v").replace("z", "j").replace("q", "k").replace("ck", "k")
            .replace("ee", "i").replace("oo", "u").replace("y", "i")
        w = w.replace(Regex("([bcdfgjklmnpqrstvx])h"), "$1")
        return w.replace(Regex("(.)\\1+"), "$1")
    }

    private val vowels = mapOf(
        'अ' to "a", 'आ' to "aa", 'इ' to "i", 'ई' to "ee", 'उ' to "u", 'ऊ' to "oo", 'ऋ' to "ri",
        'ए' to "e", 'ऐ' to "ai", 'ओ' to "o", 'औ' to "au",
    )
    private val signs = mapOf(
        'ा' to "aa", 'ि' to "i", 'ी' to "ee", 'ु' to "u", 'ू' to "oo", 'ृ' to "ri",
        'े' to "e", 'ै' to "ai", 'ो' to "o", 'ौ' to "au",
    )
    private val consonants = mapOf(
        'क' to "k", 'ख' to "kh", 'ग' to "g", 'घ' to "gh", 'ङ' to "n",
        'च' to "ch", 'छ' to "chh", 'ज' to "j", 'झ' to "jh", 'ञ' to "n",
        'ट' to "t", 'ठ' to "th", 'ड' to "d", 'ढ' to "dh", 'ण' to "n",
        'त' to "t", 'थ' to "th", 'द' to "d", 'ध' to "dh", 'न' to "n",
        'प' to "p", 'फ' to "ph", 'ब' to "b", 'भ' to "bh", 'म' to "m",
        'य' to "y", 'र' to "r", 'ल' to "l", 'व' to "v", 'श' to "sh", 'ष' to "sh", 'स' to "s", 'ह' to "h",
        '\u0958' to "k", '\u0959' to "kh", '\u095A' to "g", '\u095B' to "j",
        '\u095C' to "r", '\u095D' to "rh", '\u095E' to "f", '\u095F' to "y",
    )
    private const val VIRAMA = '्'
    private const val NUKTA = '़'

    /**
     * Devanagari to Latin letters the way names are typed in Hinglish: a consonant carries an "a"
     * unless a vowel sign or a virama follows, and a word's last consonant drops it (रमेश is ramesh,
     * not ramesha). Other letters pass through.
     */
    fun translit(s: String): String {
        val out = StringBuilder()
        s.forEachIndexed { i, ch ->
            val c = consonants[ch]
            when {
                c != null -> {
                    out.append(c)
                    var j = i + 1
                    while (s.getOrNull(j) == NUKTA) j++
                    val next = s.getOrNull(j)
                    val endOfWord = next == null || next !in '\u0900'..'\u097F'
                    if (!endOfWord && next != VIRAMA && next !in signs) out.append('a')
                }
                ch in vowels -> out.append(vowels.getValue(ch))
                ch in signs -> out.append(signs.getValue(ch))
                ch == 'ं' || ch == 'ँ' -> out.append('n')
                ch == VIRAMA || ch == NUKTA || ch == 'ः' -> Unit
                else -> out.append(ch)
            }
        }
        return out.toString()
    }
}
