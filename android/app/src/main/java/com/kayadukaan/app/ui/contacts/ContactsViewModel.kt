package com.kayadukaan.app.ui.contacts

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.Customer
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.auth.Phone
import com.kayadukaan.app.data.contacts.ContactsSource
import com.kayadukaan.app.data.contacts.NameMatch
import com.kayadukaan.app.data.contacts.PhoneContact
import com.kayadukaan.app.data.session.SessionRepository
import com.kayadukaan.app.data.shop.ShopRepository
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

enum class ContactsNotice { Saved, Removed, MemberPhone, BadPhone, OwnerOnly, Network, Server, ReadFailed }

/** A question the owner answers before anything is sent: nothing is saved without it. */
sealed interface Ask {
    val customer: Customer

    /** [contact] is the name in the phone book, "" for a typed number; [sharedWith] is the customer who already has it. */
    data class Save(override val customer: Customer, val phone: String, val contact: String, val sharedWith: String? = null) : Ask

    data class Remove(override val customer: Customer) : Ask
}

data class ContactsUi(
    val loading: Boolean = true,
    val customers: List<Customer> = emptyList(),
    val owner: Boolean = true,
    /** The phone book, read on the phone and kept only in memory; null until the owner allows it. */
    val contacts: List<PhoneContact>? = null,
    val reading: Boolean = false,
    val ask: Ask? = null,
    val saving: Boolean = false,
) {
    val missing get() = customers.filter { it.phone.isEmpty() }
    val saved get() = customers.filter { it.phone.isNotEmpty() }
}

class ContactsViewModel(
    private val shop: ShopRepository,
    private val sessions: SessionRepository,
    private val source: ContactsSource,
) : ViewModel() {
    private val _ui = MutableStateFlow(ContactsUi())
    val ui: StateFlow<ContactsUi> = _ui.asStateFlow()

    private val _notices = Channel<ContactsNotice>(Channel.BUFFERED)
    val notices = _notices.receiveAsFlow()

    private var shopId = 0L

    init {
        viewModelScope.launch {
            val s = sessions.session.first() ?: return@launch
            shopId = s.shopId
            _ui.update { it.copy(owner = s.role != "helper") }
            load()
        }
    }

    private suspend fun load() {
        when (val r = shop.state(shopId)) {
            is Outcome.Ok -> _ui.update { it.copy(loading = false, customers = r.value.customers) }
            is Outcome.Fail -> {
                _ui.update { it.copy(loading = false) }
                fail(r.error)
            }
        }
    }

    /** Reads the phone book once the owner allowed it. */
    fun readContacts() {
        if (_ui.value.contacts != null || _ui.value.reading) return
        _ui.update { it.copy(reading = true) }
        viewModelScope.launch {
            val list = runCatching { source.load() }.getOrNull()
            _ui.update { it.copy(reading = false, contacts = list) }
            if (list == null) _notices.send(ContactsNotice.ReadFailed)
        }
    }

    fun suggestions(c: Customer): List<PhoneContact> =
        _ui.value.contacts?.let { NameMatch.suggest(c.name, c.aliases, it) }.orEmpty()

    fun search(query: String): List<PhoneContact> = _ui.value.contacts?.let { NameMatch.search(query, it) }.orEmpty()

    fun choose(c: Customer, contact: PhoneContact) {
        _ui.update { it.copy(ask = Ask.Save(c, contact.phone, contact.name)) }
    }

    fun chooseTyped(c: Customer, typed: String) {
        val phone = Phone.normalize(typed)
        if (phone == null) {
            _notices.trySend(ContactsNotice.BadPhone)
            return
        }
        _ui.update { it.copy(ask = Ask.Save(c, phone, "")) }
    }

    fun askRemove(c: Customer) {
        _ui.update { it.copy(ask = Ask.Remove(c)) }
    }

    fun dismiss() {
        _ui.update { it.copy(ask = null) }
    }

    /** The owner's one tap: only now does the number leave the phone. */
    fun confirm() {
        val ask = _ui.value.ask ?: return
        if (_ui.value.saving || shopId == 0L) return
        _ui.update { it.copy(saving = true) }
        viewModelScope.launch {
            when (ask) {
                is Ask.Save -> when (val r = shop.setCustomerPhone(shopId, ask.customer.id, ask.phone, shared = ask.sharedWith != null)) {
                    is Outcome.Ok -> done(ask.customer.id, r.value, ContactsNotice.Saved)
                    is Outcome.Fail -> if (r.error.code == ApiError.PHONE_SAVED && ask.sharedWith == null) {
                        _ui.update { it.copy(ask = ask.copy(sharedWith = r.error.name.orEmpty())) }
                    } else {
                        _ui.update { it.copy(ask = null) }
                        fail(r.error)
                    }
                }
                is Ask.Remove -> when (val r = shop.clearCustomerPhone(shopId, ask.customer.id)) {
                    is Outcome.Ok -> done(ask.customer.id, "", ContactsNotice.Removed)
                    is Outcome.Fail -> {
                        _ui.update { it.copy(ask = null) }
                        fail(r.error)
                    }
                }
            }
            _ui.update { it.copy(saving = false) }
        }
    }

    private suspend fun done(id: Long, phone: String, notice: ContactsNotice) {
        _ui.update { u -> u.copy(ask = null, customers = u.customers.map { if (it.id == id) it.copy(phone = phone) else it }) }
        _notices.send(notice)
    }

    private suspend fun fail(e: ApiError) {
        _notices.send(
            when {
                e.isNetwork -> ContactsNotice.Network
                e.code == ApiError.MEMBER_PHONE -> ContactsNotice.MemberPhone
                e.code == ApiError.BAD_PHONE -> ContactsNotice.BadPhone
                e.code == ApiError.OWNER_ONLY -> ContactsNotice.OwnerOnly
                else -> ContactsNotice.Server
            },
        )
    }

    override fun onCleared() {
        _ui.update { it.copy(contacts = null) }
    }
}
