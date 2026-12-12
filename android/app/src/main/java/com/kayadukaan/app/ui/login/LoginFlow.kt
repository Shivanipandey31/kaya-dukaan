package com.kayadukaan.app.ui.login

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StartResponse
import com.kayadukaan.app.data.api.StatusResponse
import com.kayadukaan.app.data.auth.AuthRepository
import com.kayadukaan.app.data.auth.Phone
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.time.OffsetDateTime

enum class LoginError { BadPhone, TooMany, WhatsAppOff, Expired, NoSession, Network, Server }

sealed interface LoginState {
    data class EnterPhone(
        val phone: String = "",
        val error: LoginError? = null,
        val sending: Boolean = false,
    ) : LoginState {
        val valid get() = Phone.isValid(phone)
    }

    data class Waiting(
        val phone: String,
        val start: StartResponse,
        val secondsLeft: Long,
        val offline: Boolean = false,
        val sending: Boolean = false,
        val error: LoginError? = null,
    ) : LoginState

    data class Expired(
        val phone: String,
        val sending: Boolean = false,
        val error: LoginError? = null,
    ) : LoginState

    data class Verified(val phone: String, val status: StatusResponse) : LoginState
}

sealed interface LoginEffect {
    data class OpenWhatsApp(val link: String) : LoginEffect
}

fun ApiError.toLoginError(): LoginError = when (code) {
    ApiError.BAD_PHONE -> LoginError.BadPhone
    ApiError.TOO_MANY -> LoginError.TooMany
    ApiError.WHATSAPP_OFF -> LoginError.WhatsAppOff
    ApiError.BAD_TOKEN -> LoginError.Expired
    ApiError.NO_SESSION -> LoginError.NoSession
    ApiError.NETWORK -> LoginError.Network
    else -> if (status == 429) LoginError.TooMany else LoginError.Server
}

/**
 * The WhatsApp sign-up as a state machine: phone → code asked for → waiting (polling /status and
 * counting down) → verified, or expired, with every error from the contract on the way.
 */
class LoginFlow(
    private val scope: CoroutineScope,
    private val auth: AuthRepository,
    private val lang: () -> String,
    private val now: () -> Long = System::currentTimeMillis,
    private val pollMs: Long = 2_000,
    private val codeLifeMs: Long = 10 * 60_000,
) {
    private val _state = MutableStateFlow<LoginState>(LoginState.EnterPhone())
    val state: StateFlow<LoginState> = _state.asStateFlow()

    private val _effects = Channel<LoginEffect>(Channel.BUFFERED)
    val effects = _effects.receiveAsFlow()

    private var waitJob: Job? = null

    // One status call at a time: the server hands out the session only once, so two answers in
    // flight could let the one without it win.
    private val polling = Mutex()

    fun onPhoneChange(text: String) {
        _state.update { s -> if (s is LoginState.EnterPhone) s.copy(phone = Phone.clean(text), error = null) else s }
    }

    fun submit() {
        val s = _state.value as? LoginState.EnterPhone ?: return
        if (s.sending) return
        val phone = Phone.normalize(s.phone)
        if (phone == null) {
            _state.value = s.copy(error = LoginError.BadPhone)
            return
        }
        _state.value = s.copy(sending = true, error = null)
        start(phone)
    }

    /** Asks for a fresh code from the waiting or expired screen. */
    fun resend() {
        val phone = when (val s = _state.value) {
            is LoginState.Waiting -> if (s.sending) return else s.phone.also { _state.value = s.copy(sending = true, error = null) }
            is LoginState.Expired -> if (s.sending) return else s.phone.also { _state.value = s.copy(sending = true, error = null) }
            else -> return
        }
        start(phone)
    }

    fun changeNumber() {
        val phone = when (val s = _state.value) {
            is LoginState.Waiting -> s.phone
            is LoginState.Expired -> s.phone
            else -> return
        }
        waitJob?.cancel()
        _state.value = LoginState.EnterPhone(phone = phone)
    }

    /** Back to the phone field, for when a verified sign-up could not be turned into a session. */
    fun restart(error: LoginError?) {
        waitJob?.cancel()
        val phone = when (val s = _state.value) {
            is LoginState.Waiting -> s.phone
            is LoginState.Verified -> s.phone
            else -> ""
        }
        _state.value = LoginState.EnterPhone(phone = phone, error = error)
    }

    fun openWhatsAppAgain() {
        val s = _state.value as? LoginState.Waiting ?: return
        _effects.trySend(LoginEffect.OpenWhatsApp(s.start.waLink))
    }

    /** Checks at once, for when the person comes back from WhatsApp. */
    fun checkNow() {
        val s = _state.value as? LoginState.Waiting ?: return
        scope.launch { poll(s.start.token) }
    }

    private fun start(phone: String) {
        waitJob?.cancel()
        scope.launch {
            when (val r = auth.start(phone, lang())) {
                is Outcome.Ok -> {
                    val deadline = deadline(r.value.expiresAt)
                    _state.value = LoginState.Waiting(phone, r.value, secondsLeft(deadline))
                    _effects.trySend(LoginEffect.OpenWhatsApp(r.value.waLink))
                    waitJob = scope.launch { waitFor(r.value.token, deadline) }
                }
                is Outcome.Fail -> failStart(phone, r.error.toLoginError())
            }
        }
    }

    private fun failStart(phone: String, error: LoginError) {
        _state.update { s ->
            when (s) {
                is LoginState.EnterPhone -> s.copy(sending = false, error = error)
                is LoginState.Waiting -> s.copy(sending = false, error = error)
                is LoginState.Expired -> s.copy(sending = false, error = error)
                else -> LoginState.EnterPhone(phone = phone, error = error)
            }
        }
    }

    private suspend fun waitFor(token: String, deadline: Long) {
        var sincePoll = 0L
        while (true) {
            delay(TICK_MS)
            sincePoll += TICK_MS
            val left = secondsLeft(deadline)
            val current = _state.value as? LoginState.Waiting ?: return
            if (current.start.token != token) return
            if (left <= 0) {
                _state.value = LoginState.Expired(current.phone)
                return
            }
            _state.value = current.copy(secondsLeft = left)
            if (sincePoll >= pollMs) {
                sincePoll = 0
                if (poll(token)) return
            }
        }
    }

    /** Asks the server once. True when the wait is over (verified or expired). */
    private suspend fun poll(token: String): Boolean = polling.withLock {
        val before = _state.value as? LoginState.Waiting ?: return true
        if (before.start.token != token) return true
        val r = auth.status(token)
        val current = _state.value as? LoginState.Waiting ?: return true
        if (current.start.token != token) return true
        return when (r) {
            is Outcome.Ok -> when (r.value.status) {
                StatusResponse.VERIFIED -> {
                    waitJob?.cancel()
                    _state.value = LoginState.Verified(current.phone, r.value)
                    true
                }
                StatusResponse.EXPIRED -> {
                    _state.value = LoginState.Expired(current.phone)
                    true
                }
                else -> {
                    if (current.offline) _state.value = current.copy(offline = false)
                    false
                }
            }
            is Outcome.Fail -> when (r.error.toLoginError()) {
                LoginError.Expired -> {
                    _state.value = LoginState.Expired(current.phone)
                    true
                }
                else -> {
                    _state.value = current.copy(offline = true)
                    false
                }
            }
        }
    }

    private fun deadline(expiresAt: String): Long {
        val t = now()
        val server = runCatching { OffsetDateTime.parse(expiresAt).toInstant().toEpochMilli() }.getOrNull()
        val left = server?.minus(t)
        return t + if (left != null && left in 1..codeLifeMs + 60_000) left else codeLifeMs
    }

    private fun secondsLeft(deadline: Long) = ((deadline - now()) + 999).coerceAtLeast(0) / 1000

    private companion object {
        const val TICK_MS = 1_000L
    }
}
