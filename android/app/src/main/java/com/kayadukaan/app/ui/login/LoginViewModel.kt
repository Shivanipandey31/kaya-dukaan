package com.kayadukaan.app.ui.login

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.auth.AuthRepository
import com.kayadukaan.app.data.session.SessionRepository
import com.kayadukaan.app.util.Lang
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch

class LoginViewModel(auth: AuthRepository, private val sessions: SessionRepository) : ViewModel() {
    val flow = LoginFlow(viewModelScope, auth, lang = Lang::current)

    private val _signedIn = Channel<Boolean>(Channel.BUFFERED)

    /** true once the session is saved; false when saving it failed. */
    val signedIn = _signedIn.receiveAsFlow()

    init {
        viewModelScope.launch {
            flow.state.collect { s ->
                if (s is LoginState.Verified) {
                    val ok = sessions.signIn(s.status) is Outcome.Ok
                    if (!ok) flow.restart(LoginError.Server)
                    _signedIn.send(ok)
                }
            }
        }
    }
}
