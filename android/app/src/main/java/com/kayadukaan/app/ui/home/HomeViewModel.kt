package com.kayadukaan.app.ui.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.EventsClient
import com.kayadukaan.app.data.api.LiveEvent
import com.kayadukaan.app.data.api.NeedPhone
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.Reply
import com.kayadukaan.app.data.api.SayResponse
import com.kayadukaan.app.data.api.ShopState
import com.kayadukaan.app.data.auth.Phone
import com.kayadukaan.app.data.contacts.ContactsSource
import com.kayadukaan.app.data.contacts.NameMatch
import com.kayadukaan.app.data.contacts.PhoneContact
import com.kayadukaan.app.data.session.SessionRepository
import com.kayadukaan.app.data.session.SettingsStore
import com.kayadukaan.app.data.shop.ShopRepository
import com.kayadukaan.app.util.Lang
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.io.File

enum class HomeNotice { LoadFailed, VoiceFailed, NoVoiceKey, Network, NotYourShop, Server, BadPhone, MemberPhone, OwnerOnly }

/** Who still needs a number, and the contacts that may be them ([read] is false without the phone book). */
data class NumberChoice(val need: NeedPhone, val contacts: List<PhoneContact>, val read: Boolean)

data class HomeUi(
    val loading: Boolean = true,
    val refreshing: Boolean = false,
    val data: ShopState? = null,
    val live: Boolean = false,
    val busy: Boolean = false,
    val pending: String? = null,
    val reply: Reply? = null,
    val serverVoice: Boolean = true,
    val flashEntryId: Long? = null,
    val needPhone: List<NeedPhone> = emptyList(),
    val choice: NumberChoice? = null,
)

class HomeViewModel(
    private val shop: ShopRepository,
    private val sessions: SessionRepository,
    private val events: EventsClient,
    private val contactsSource: ContactsSource = ContactsSource { emptyList() },
    private val settings: SettingsStore? = null,
) : ViewModel() {
    private val _ui = MutableStateFlow(HomeUi())
    val ui: StateFlow<HomeUi> = _ui.asStateFlow()

    private val _notices = Channel<HomeNotice>(Channel.BUFFERED)
    val notices = _notices.receiveAsFlow()

    private var shopId = 0L
    private var reloadJob: Job? = null
    private var replyJob: Job? = null
    private var liveJob: Job? = null
    private var streams = 0

    /** The phone book, read only after the owner allowed it and kept in memory only. */
    private var contacts: List<PhoneContact>? = null

    init {
        viewModelScope.launch {
            shopId = sessions.session.first()?.shopId ?: return@launch
            load()
        }
        // With WEB_LOGIN=open the shop routes answer without a session, so ask /api/me to learn
        // whether this one was signed out elsewhere; a 401 there signs the app out.
        viewModelScope.launch { sessions.me() }
        viewModelScope.launch {
            when (val c = shop.config()) {
                is Outcome.Ok -> _ui.update { it.copy(serverVoice = c.value.keys.groq) }
                is Outcome.Fail -> Unit
            }
        }
    }

    /** Live updates run only while the screen is on, so a phone in a pocket keeps no stream open. */
    fun startLive() {
        if (liveJob?.isActive == true) return
        liveJob = viewModelScope.launch {
            if (shopId == 0L) shopId = sessions.session.first()?.shopId ?: return@launch
            listen()
        }
    }

    fun stopLive() {
        liveJob?.cancel()
        liveJob = null
        _ui.update { it.copy(live = false) }
    }

    private suspend fun listen() {
        events.events().collect { e ->
            when (e) {
                LiveEvent.Hello -> {
                    _ui.update { it.copy(live = true) }
                    if (streams++ > 0) scheduleReload()
                }
                is LiveEvent.ShopChanged -> if (e.shopId == shopId) scheduleReload()
                LiveEvent.Disconnected, LiveEvent.Refused -> _ui.update { it.copy(live = false) }
            }
        }
    }

    private fun scheduleReload() {
        reloadJob?.cancel()
        reloadJob = viewModelScope.launch {
            delay(120)
            load()
        }
    }

    fun refresh() {
        _ui.update { it.copy(refreshing = true) }
        viewModelScope.launch { load() }
    }

    private suspend fun load() {
        if (shopId == 0L) return
        when (val r = shop.state(shopId)) {
            is Outcome.Ok -> _ui.update { it.copy(loading = false, refreshing = false, data = r.value) }
            is Outcome.Fail -> {
                _ui.update { it.copy(loading = false, refreshing = false) }
                notice(r.error, HomeNotice.LoadFailed)
            }
        }
    }

    fun send(text: String) {
        val t = text.trim()
        if (t.isEmpty() || _ui.value.busy || shopId == 0L) return
        submit(t) { shop.say(shopId, t, Lang.current()) }
    }

    fun sendVoice(file: File, mime: String) {
        if (_ui.value.busy || shopId == 0L) return
        submit("…") {
            shop.voice(shopId, file, mime, Lang.current()).also { file.delete() }
        }
    }

    private fun submit(pending: String, call: suspend () -> Outcome<SayResponse>) {
        _ui.update { it.copy(busy = true, pending = pending) }
        viewModelScope.launch {
            when (val r = call()) {
                is Outcome.Ok -> {
                    showReply(r.value.reply)
                    r.value.reply?.needPhone?.takeIf { it.isNotEmpty() }?.let { n -> _ui.update { it.copy(needPhone = n) } }
                    load()
                }
                is Outcome.Fail -> {
                    if (r.error.code == ApiError.KEY_NOT_SET) {
                        _ui.update { it.copy(serverVoice = false) }
                        _notices.send(HomeNotice.NoVoiceKey)
                    } else {
                        notice(r.error, if (r.error.code == "stt_failed") HomeNotice.VoiceFailed else HomeNotice.Server)
                    }
                }
            }
            _ui.update { it.copy(busy = false, pending = null) }
        }
    }

    private fun showReply(reply: Reply?) {
        val entryId = reply?.card?.takeIf { it.type == "entry" }?.let { entryIdOf(it) }
        _ui.update { it.copy(reply = reply, flashEntryId = entryId) }
        replyJob?.cancel()
        replyJob = viewModelScope.launch {
            delay(8_000)
            _ui.update { it.copy(reply = null, flashEntryId = null) }
        }
    }

    fun dismissReply() {
        replyJob?.cancel()
        _ui.update { it.copy(reply = null) }
    }

    suspend fun contactsExplained(): Boolean = settings?.contactsExplained?.first() ?: true

    fun markContactsExplained() {
        viewModelScope.launch { settings?.setContactsExplained() }
    }

    /**
     * Looks for the one person Kaya could not message in the phone's contacts. One contact that fits
     * the whole name is proposed at once: Kaya then asks the owner, naming the contact, before
     * saving anything. Several, or none, are offered to choose from.
     */
    fun findNumber(allowed: Boolean) {
        val need = _ui.value.needPhone.singleOrNull() ?: return
        _ui.update { it.copy(needPhone = emptyList()) }
        viewModelScope.launch {
            if (allowed && contacts == null) contacts = runCatching { contactsSource.load() }.getOrNull()
            val book = contacts
            val aliases = _ui.value.data?.customers?.firstOrNull { need.kind == NeedPhone.CUSTOMER && it.id == need.id }?.aliases.orEmpty()
            when (val p = if (book == null) NameMatch.Pick.None else NameMatch.pick(need.name, aliases, book)) {
                is NameMatch.Pick.One -> propose(need, p.contact.phone, p.contact.name)
                is NameMatch.Pick.Several -> _ui.update { it.copy(choice = NumberChoice(need, p.contacts, read = true)) }
                NameMatch.Pick.None -> _ui.update { it.copy(choice = NumberChoice(need, emptyList(), read = book != null)) }
            }
        }
    }

    fun searchContacts(query: String): List<PhoneContact> = contacts?.let { NameMatch.search(query, it) }.orEmpty()

    fun choose(need: NeedPhone, contact: PhoneContact) = propose(need, contact.phone, contact.name)

    fun chooseTyped(need: NeedPhone, typed: String) {
        val phone = Phone.normalize(typed)
        if (phone == null) {
            _notices.trySend(HomeNotice.BadPhone)
            return
        }
        propose(need, phone, "")
    }

    fun dismissNeedPhone() {
        _ui.update { it.copy(needPhone = emptyList(), choice = null) }
    }

    private fun propose(need: NeedPhone, phone: String, contact: String) {
        _ui.update { it.copy(choice = null) }
        if (_ui.value.busy || shopId == 0L) return
        submit("…") { shop.proposePhone(shopId, need, phone, contact, Lang.current()) }
    }

    private suspend fun notice(e: ApiError, fallback: HomeNotice) {
        _notices.send(
            when {
                e.isNetwork -> HomeNotice.Network
                e.code == ApiError.NOT_YOUR_SHOP -> HomeNotice.NotYourShop
                e.code == ApiError.MEMBER_PHONE -> HomeNotice.MemberPhone
                e.code == ApiError.OWNER_ONLY -> HomeNotice.OwnerOnly
                e.code == ApiError.BAD_PHONE -> HomeNotice.BadPhone
                else -> fallback
            },
        )
    }
}
