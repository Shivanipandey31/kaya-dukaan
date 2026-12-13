package com.kayadukaan.app.push

/** Where a tapped notification opens. The server names a screen; anything unknown opens nothing. */
object PushTarget {
    const val EXTRA_SCREEN = "screen"
    const val EXTRA_SHOP = "shop_id"
    const val HOME = "home"

    /** The list of khatas whose number is still to be chosen from several contacts. */
    const val NUMBERS = "numbers"

    private val known = setOf(HOME, NUMBERS)

    fun screen(value: String?): String? = value?.takeIf { it in known }

    /** The shop a notification is about, so a tap opens that shop; null when it names none. */
    fun shop(value: String?): Long? = value?.toLongOrNull()?.takeIf { it > 0 }

    /** The shop and khata of a silent "this khata needs a number" push, or null for any other. */
    fun needPhone(data: Map<String, String>): Pair<Long, Long>? {
        if (data["kind"] != "need_phone") return null
        val shop = data["shop_id"]?.toLongOrNull() ?: return null
        val customer = data["customer_id"]?.toLongOrNull() ?: return null
        return (shop to customer).takeIf { shop > 0 && customer > 0 }
    }
}
