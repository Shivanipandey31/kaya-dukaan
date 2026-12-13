package com.kayadukaan.app.ui.login

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.SignedIn
import com.kayadukaan.app.data.auth.AuthRepository
import com.kayadukaan.app.data.auth.Phone
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** Every error the sign-in API answers with (see the README's Signing up), and the app's own two. */
enum class LoginError {
    BadPhone, Wait, TooMany, Busy, WhatsAppOff, SendFailed,
    BadCode, WrongCode, TooManyTries, CodeExpired,
    NoSession, Network, Server,
}

sealed interface LoginState {
    data class EnterPhone(
        val phone: String = "",
        val error: LoginError? = null,
        val sending: Boolean = false,
    ) : LoginState {
        val valid get() = Phone.isValid(phone)
    }

    /** Kaya sent a code on WhatsApp; the person types it here. */
    data class EnterCode(
        val phone: String,
        val code: String = "",
        val resendIn: Long = 0,
        val verifying: Boolean = false,
        val sending: Boolean = false,
        val error: LoginError? = null,
        val triesLeft: Int? = null,
    ) : LoginState

    data class Verified(val phone: String, val signedIn: SignedIn) : LoginState
}

fun ApiError.toLoginError(): LoginError = when (code) {
    ApiError.BAD_PHONE -> LoginError.BadPhone
    ApiError.WAIT -> LoginError.Wait
    ApiError.TOO_MANY -> LoginError.TooMany
    ApiError.BUSY -> LoginError.Busy
    ApiError.WHATSAPP_OFF -> LoginError.WhatsAppOff
    ApiError.SEND_FAILED -> LoginError.SendFailed
    ApiError.BAD_CODE -> LoginError.BadCode
    ApiError.WRONG_CODE -> LoginError.WrongCode
    ApiError.TOO_MANY_TRIES -> LoginError.TooManyTries
    ApiError.CODE_EXPIRED -> LoginError.CodeExpired
    ApiError.NO_SESSION -> LoginError.NoSession
    ApiError.NETWORK -> LoginError.Network
    else -> if (status == 429) LoginError.TooMany else LoginError.Server
}

/** The code as typed or pasted: its digits (Devanagari ones too), at most 6. */
fun codeDigits(input: String): String = buildString {
    for (c in input) {
        when (c) {
            in '0'..'9' -> append(c)
            in '०'..'९' -> append('0' + (c - '०'))
        }
    }
}.take(CODE_LENGTH)

const val CODE_LENGTH = 6

/**
 * Signing in as a state machine: the number → Kaya sends a code on WhatsApp → the code typed here
 * (sent once it has 6 digits) → signed in. The code screen counts down to when another code may be
 * asked for, and every error from the API is kept for the screen to say.
 */
class LoginFlow(
    private val scope: CoroutineScope,
    private val auth: AuthRepository,
    private val lang: () -> String,
) {
    private val _state = MutableStateFlow<LoginState>(LoginState.EnterPhone())
    val state: StateFlow<LoginState> = _state.asStateFlow()

    private var ticker: Job? = null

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

    fun onCodeChange(text: String) {
        val s = _state.value as? LoginState.EnterCode ?: return
        if (s.verifying) return
        val code = codeDigits(text)
        _state.value = s.copy(code = code, error = if (code == s.code) s.error else null)
        if (code.length == CODE_LENGTH && code != s.code) verify()
    }

    fun verify() {
        val s = _state.value as? LoginState.EnterCode ?: return
        if (s.verifying || s.sending) return
        if (s.code.length != CODE_LENGTH) {
            _state.value = s.copy(error = LoginError.BadCode)
            return
        }
        _state.value = s.copy(verifying = true, error = null)
        scope.launch {
            val r = auth.verify(s.phone, s.code)
            val now = _state.value as? LoginState.EnterCode ?: return@launch
            if (now.phone != s.phone) return@launch
            when (r) {
                is Outcome.Ok -> {
                    ticker?.cancel()
                    _state.value = LoginState.Verified(s.phone, r.value)
                }
                is Outcome.Fail -> {
                    val e = r.error.toLoginError()
                    _state.value = now.copy(
                        verifying = false,
                        error = e,
                        triesLeft = r.error.triesLeft,
                        // A wrong code is typed again; a used-up or expired one needs a new code.
                        code = if (e == LoginError.Network || e == LoginError.Server) now.code else "",
                    )
                }
            }
        }
    }

    /** Asks Kaya for a new code from the code screen, once the countdown is over. */
    fun resend() {
        val s = _state.value as? LoginState.EnterCode ?: return
        if (s.sending || s.verifying || s.resendIn > 0) return
        _state.value = s.copy(sending = true, error = null)
        start(s.phone)
    }

    fun changeNumber() {
        val s = _state.value as? LoginState.EnterCode ?: return
        ticker?.cancel()
        _state.value = LoginState.EnterPhone(phone = s.phone)
    }

    /** Back to the number, for when a right code could not be turned into a session. */
    fun restart(error: LoginError?) {
        ticker?.cancel()
        val phone = when (val s = _state.value) {
            is LoginState.EnterCode -> s.phone
            is LoginState.Verified -> s.phone
            is LoginState.EnterPhone -> s.phone
        }
        _state.value = LoginState.EnterPhone(phone = phone, error = error)
    }

    private fun start(phone: String) {
        scope.launch {
            when (val r = auth.start(phone, lang())) {
                is Outcome.Ok -> {
                    _state.value = LoginState.EnterCode(phone, resendIn = r.value.resendAfter.coerceIn(0, MAX_WAIT_S))
                    countDown()
                }
                is Outcome.Fail -> failStart(phone, r.error)
            }
        }
    }

    private fun failStart(phone: String, error: ApiError) {
        val e = error.toLoginError()
        _state.update { s ->
            when (s) {
                is LoginState.EnterPhone -> s.copy(sending = false, error = e)
                is LoginState.EnterCode -> {
                    // Only the one-minute wait is a countdown; a daily cap would count for hours.
                    val wait = if (e == LoginError.Wait) (error.retryAfter ?: 0).coerceIn(0, MAX_WAIT_S) else 0
                    s.copy(sending = false, error = e, resendIn = wait)
                }
                else -> LoginState.EnterPhone(phone = phone, error = e)
            }
        }
        if ((_state.value as? LoginState.EnterCode)?.resendIn?.let { it > 0 } == true) countDown()
    }

    private fun countDown() {
        ticker?.cancel()
        ticker = scope.launch {
            while (true) {
                val s = _state.value as? LoginState.EnterCode ?: return@launch
                if (s.resendIn <= 0) return@launch
                delay(TICK_MS)
                _state.update { c -> if (c is LoginState.EnterCode && c.resendIn > 0) c.copy(resendIn = c.resendIn - 1) else c }
            }
        }
    }

    private companion object {
        const val TICK_MS = 1_000L
        const val MAX_WAIT_S = 300L
    }
}
