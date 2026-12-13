package com.kayadukaan.app.push

/** Where a tapped notification opens. The server names a screen; anything unknown opens nothing. */
object PushTarget {
    const val EXTRA_SCREEN = "screen"
    const val HOME = "home"

    private val known = setOf(HOME)

    fun screen(value: String?): String? = value?.takeIf { it in known }
}
