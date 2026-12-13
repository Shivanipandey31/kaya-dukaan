package com.kayadukaan.app.ui.login

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.auth.AuthRepository
import com.kayadukaan.app.data.session.SessionRepository
import com.kayadukaan.app.ui.whatsapp.WhatsAppLink
import com.kayadukaan.app.util.Lang
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch

class LoginViewModel(auth: AuthRepository, private val sessions: SessionRepository) : ViewModel() {
    val flow = LoginFlow(viewModelScope, auth, lang = Lang::current)

    /** The "Chat with Kaya on WhatsApp" step, for an owner whose shop has no WhatsApp yet. */
    val link = WhatsAppLink(viewModelScope, sessions)

    private val _linkStep = MutableStateFlow(false)
    val linkStep: StateFlow<Boolean> = _linkStep.asStateFlow()

    private val _signedIn = Channel<Boolean>(Channel.BUFFERED)

    /** true once the session is saved and there is nothing left to do here; false when saving failed. */
    val signedIn = _signedIn.receiveAsFlow()

    init {
        viewModelScope.launch {
            flow.state.collect { s ->
                if (s is LoginState.Verified) {
                    when (val r = sessions.signIn(s.signedIn)) {
                        is Outcome.Ok -> if (needsLink(s)) {
                            _linkStep.value = true
                            link.load()
                        } else {
                            _signedIn.send(true)
                        }
                        is Outcome.Fail -> {
                            flow.restart(r.error.toLoginError())
                            _signedIn.send(false)
                        }
                    }
                }
            }
        }
    }

    /** Leaves the WhatsApp step for the khata; the owner can link later from Settings. */
    fun done() {
        viewModelScope.launch { _signedIn.send(true) }
    }
}

/** Only an owner whose shop has no WhatsApp yet is asked to link one; anyone else opens the khata. */
fun needsLink(s: LoginState.Verified): Boolean = s.signedIn.linkWhatsApp && s.signedIn.role == "owner"
