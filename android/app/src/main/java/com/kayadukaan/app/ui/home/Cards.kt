package com.kayadukaan.app.ui.home

import com.kayadukaan.app.data.api.Card
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.longOrNull

/** The "entry" card Kaya sends after writing to the khata. */
data class EntryCard(val kind: String, val customer: String, val amount: Long, val balance: Long, val items: String)

private fun JsonObject.str(k: String) = (this[k] as? JsonPrimitive)?.takeIf { it.isString }?.content.orEmpty()
private fun JsonObject.long(k: String) = (this[k] as? JsonPrimitive)?.longOrNull ?: 0L

fun entryCardOf(card: Card?): EntryCard? {
    if (card?.type != "entry") return null
    val d = card.data as? JsonObject ?: return null
    return EntryCard(d.str("kind"), d.str("customer"), d.long("amount"), d.long("balance"), d.str("items"))
}

fun entryIdOf(card: Card): Long? = (card.data as? JsonObject)?.let { (it["entry_id"] as? JsonPrimitive)?.longOrNull }

/** Kaya's saved messages keep the card in meta.card. */
fun cardOfMeta(meta: kotlinx.serialization.json.JsonElement?): Card? {
    val m = meta as? JsonObject ?: return null
    val c = m["card"] as? JsonObject ?: return null
    val type = (c["type"] as? JsonPrimitive)?.content ?: return null
    return Card(type, c["data"])
}

