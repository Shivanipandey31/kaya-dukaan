package com.kayadukaan.app.data.contacts

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.NoPhoneCustomer
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.shop.ShopRepository

/** A khata that several contacts fit, for the owner to choose from. */
data class NumberChoice(val customer: NoPhoneCustomer, val contacts: List<PhoneContact>)

/** What saving one number came to. */
sealed interface Saved {
    data object Ok : Saved

    /** Another khata of the shop already has the number; [name] is that khata. */
    data class Taken(val name: String) : Saved

    data class Failed(val error: ApiError) : Saved
}

/** What matching every khata without a number came to: [filled] saved on their own, [choices] to make. */
data class FillAll(val filled: Int, val choices: List<NumberChoice>, val failed: Boolean)

/**
 * Fills khatas' numbers from the phone's contacts, matched on the phone. The phone book is read
 * only when [allowed] says the owner allowed it, is kept in memory for one run, and never leaves
 * the phone: each call to the server carries one khata's one number, and nothing else.
 */
class NumberFill(
    private val shop: ShopRepository,
    private val contacts: ContactsSource,
    private val allowed: () -> Boolean,
) {
    /**
     * Looks up one new khata. One fitting number is saved with nothing shown; several come back for
     * the owner to choose; none, or contacts not allowed, does nothing: Kaya asks on WhatsApp at the
     * khata's first reminder instead.
     */
    suspend fun one(shopId: Long, customerId: Long): NumberChoice? {
        if (!allowed()) return null
        val customer = when (val r = shop.customersWithoutPhone(shopId)) {
            is Outcome.Ok -> r.value.firstOrNull { it.id == customerId } ?: return null
            is Outcome.Fail -> return null
        }
        val book = read() ?: return null
        return when (val p = NameMatch.pick(customer.name, customer.aliases, book)) {
            is NameMatch.Pick.One -> {
                save(shopId, customer.id, p.contact.phone)
                null
            }
            is NameMatch.Pick.Several -> NumberChoice(customer, p.contacts)
            NameMatch.Pick.None -> null
        }
    }

    /** Matches every khata without a number in one go, as when the owner allows contacts later. */
    suspend fun all(shopId: Long): FillAll {
        if (!allowed()) return FillAll(0, emptyList(), failed = false)
        val list = when (val r = shop.customersWithoutPhone(shopId)) {
            is Outcome.Ok -> r.value
            is Outcome.Fail -> return FillAll(0, emptyList(), failed = true)
        }
        if (list.isEmpty()) return FillAll(0, emptyList(), failed = false)
        val book = read() ?: return FillAll(0, emptyList(), failed = true)
        var filled = 0
        var failed = false
        val choices = mutableListOf<NumberChoice>()
        // A number saved here is taken: it is not offered for the next khata as well.
        val used = mutableSetOf<String>()
        for (c in list) {
            when (val p = NameMatch.pick(c.name, c.aliases, book.filter { it.phone !in used })) {
                is NameMatch.Pick.One -> when (save(shopId, c.id, p.contact.phone)) {
                    Saved.Ok -> {
                        filled++
                        used += p.contact.phone
                    }
                    is Saved.Taken -> Unit
                    is Saved.Failed -> failed = true
                }
                is NameMatch.Pick.Several -> choices += NumberChoice(c, p.contacts)
                NameMatch.Pick.None -> Unit
            }
        }
        return FillAll(filled, choices, failed)
    }

    /** Saves the number the owner chose for a khata. */
    suspend fun save(shopId: Long, customerId: Long, phone: String): Saved =
        when (val r = shop.setCustomerPhone(shopId, customerId, phone)) {
            is Outcome.Ok -> Saved.Ok
            is Outcome.Fail ->
                if (r.error.code == ApiError.PHONE_SAVED) Saved.Taken(r.error.name.orEmpty()) else Saved.Failed(r.error)
        }

    private suspend fun read(): List<PhoneContact>? = runCatching { contacts.load() }.getOrNull()
}
