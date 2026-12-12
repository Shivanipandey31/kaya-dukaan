package com.kayadukaan.app.util

import androidx.annotation.StringRes
import androidx.appcompat.app.AppCompatDelegate
import androidx.core.os.LocaleListCompat
import com.kayadukaan.app.R
import java.util.Locale

/** The app speaks Hindi, English, Kannada or Tamil; anything else falls back to English. */
object Lang {
    const val HI = "hi"
    const val EN = "en"
    const val KN = "kn"
    const val TA = "ta"

    val all = listOf(HI, EN, KN, TA)

    /** Each language's own name, the same in every language of the app. */
    @StringRes
    fun nameRes(lang: String): Int = when (lang) {
        HI -> R.string.lang_hindi
        KN -> R.string.lang_kannada
        TA -> R.string.lang_tamil
        else -> R.string.lang_english
    }

    fun current(): String {
        val app = AppCompatDelegate.getApplicationLocales()
        val locale = if (app.isEmpty) Locale.getDefault() else app[0] ?: Locale.getDefault()
        return fromTag(locale.language)
    }

    fun device(): String = fromTag(Locale.getDefault().language)

    /** "kn-IN", "ta_IN" or "hi" to the app's code. */
    fun fromTag(tag: String?): String {
        val code = tag.orEmpty().lowercase().substringBefore('-').substringBefore('_')
        return code.takeIf { it in all } ?: EN
    }

    /** The Indian locale tag for a code, as Android and voice typing want it. */
    fun tag(lang: String): String = fromTag(lang) + "-IN"

    fun apply(lang: String) {
        val tag = tag(lang)
        if (AppCompatDelegate.getApplicationLocales().toLanguageTags() != tag) {
            AppCompatDelegate.setApplicationLocales(LocaleListCompat.forLanguageTags(tag))
        }
    }
}
