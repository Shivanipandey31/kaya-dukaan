package com.kayadukaan.app.util

import androidx.appcompat.app.AppCompatDelegate
import androidx.core.os.LocaleListCompat
import java.util.Locale

/** The app speaks Hindi or English; anything else falls back to English. */
object Lang {
    const val HI = "hi"
    const val EN = "en"

    fun current(): String {
        val app = AppCompatDelegate.getApplicationLocales()
        val locale = if (app.isEmpty) Locale.getDefault() else app[0] ?: Locale.getDefault()
        return fromTag(locale.language)
    }

    fun device(): String = fromTag(Locale.getDefault().language)

    fun fromTag(tag: String?): String = if (tag?.startsWith(HI) == true) HI else EN

    fun apply(lang: String) {
        val tag = if (lang == HI) "hi-IN" else "en-IN"
        if (AppCompatDelegate.getApplicationLocales().toLanguageTags() != tag) {
            AppCompatDelegate.setApplicationLocales(LocaleListCompat.forLanguageTags(tag))
        }
    }
}
