package com.kayadukaan.app.ui.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.DeviceSession
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.session.SessionRepository
import com.kayadukaan.app.data.session.SettingsStore
import com.kayadukaan.app.data.shop.ShopRepository
import com.kayadukaan.app.ui.whatsapp.WhatsAppLink
import com.kayadukaan.app.util.Lang
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class SettingsUi(
    val shopId: Long = 0,
    val shopName: String = "",
    val role: String = "",
    val devices: List<DeviceSession> = emptyList(),
    val devicesFailed: Boolean = false,
    val loadingDevices: Boolean = true,
    val mocked: Boolean = false,
    val serverUrl: String = "",
    /** The last four digits of the owner's linked WhatsApp, "" for none. */
    val whatsappLinked: String = "",
    val unlinking: Boolean = false,
)

sealed interface SettingsEvent {
    data object LoggedOut : SettingsEvent
    data object ServerSaved : SettingsEvent
    data object ServerInvalid : SettingsEvent
    data object WhatsAppUnlinked : SettingsEvent
    data class Failed(val error: ApiError) : SettingsEvent
}

class SettingsViewModel(
    private val sessions: SessionRepository,
    private val settings: SettingsStore,
    private val shop: ShopRepository,
) : ViewModel() {
    private val _ui = MutableStateFlow(SettingsUi(mocked = sessions.mocked))
    val ui: StateFlow<SettingsUi> = _ui.asStateFlow()

    private val _events = Channel<SettingsEvent>(Channel.BUFFERED)
    val events = _events.receiveAsFlow()

    /** "Chat with Kaya on WhatsApp", for linking again after Unlink or moving to another number. */
    val link = WhatsAppLink(viewModelScope, sessions)

    init {
        viewModelScope.launch {
            val s = sessions.session.first()
            _ui.update { it.copy(shopId = s?.shopId ?: 0, role = s?.role.orEmpty(), serverUrl = settings.serverUrl.first()) }
            when (val me = sessions.me()) {
                is Outcome.Ok -> _ui.update {
                    it.copy(role = me.value.role.ifEmpty { it.role }, shopName = me.value.shopName, whatsappLinked = me.value.whatsappLinked)
                }
                is Outcome.Fail -> Unit
            }
        }
        loadDevices()
    }

    fun loadDevices() {
        _ui.update { it.copy(loadingDevices = true, devicesFailed = false) }
        viewModelScope.launch {
            when (val r = sessions.devices()) {
                is Outcome.Ok -> _ui.update { it.copy(devices = r.value, loadingDevices = false) }
                is Outcome.Fail -> _ui.update { it.copy(devicesFailed = true, loadingDevices = false) }
            }
        }
    }

    fun removeDevice(d: DeviceSession) {
        viewModelScope.launch {
            if (d.current) {
                logout()
                return@launch
            }
            if (sessions.removeDevice(d.id) is Outcome.Ok) loadDevices()
        }
    }

    fun unlinkWhatsApp() {
        if (_ui.value.unlinking) return
        _ui.update { it.copy(unlinking = true) }
        viewModelScope.launch {
            val r = sessions.unlinkWhatsApp()
            _ui.update { it.copy(unlinking = false, whatsappLinked = if (r is Outcome.Ok) "" else it.whatsappLinked) }
            when (r) {
                is Outcome.Ok -> _events.send(SettingsEvent.WhatsAppUnlinked)
                // Unlinked elsewhere meanwhile: the box is out of date, not wrong.
                is Outcome.Fail -> if (r.error.code == ApiError.NOT_LINKED) {
                    _ui.update { it.copy(whatsappLinked = "") }
                } else {
                    _events.send(SettingsEvent.Failed(r.error))
                }
            }
        }
    }

    fun logout() {
        viewModelScope.launch {
            sessions.logout()
            _events.send(SettingsEvent.LoggedOut)
        }
    }

    fun setLanguage(lang: String) {
        val id = _ui.value.shopId
        if (id > 0) viewModelScope.launch { shop.setLang(id, lang) }
        Lang.apply(lang)
    }

    fun saveServer(url: String) {
        val u = url.trim()
        viewModelScope.launch {
            if (!(u.startsWith("http://") || u.startsWith("https://")) || u.length < 10) {
                _events.send(SettingsEvent.ServerInvalid)
                return@launch
            }
            settings.setServerUrl(u)
            _ui.update { it.copy(serverUrl = u) }
            _events.send(SettingsEvent.ServerSaved)
        }
    }
}
