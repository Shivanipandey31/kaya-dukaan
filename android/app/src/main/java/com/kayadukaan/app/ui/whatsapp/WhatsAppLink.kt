package com.kayadukaan.app.ui.whatsapp

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.LinkCode
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.session.SessionRepository
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch

/** The owner's "Chat with Kaya on WhatsApp": a fresh link code each time it is asked for. */
sealed interface LinkState {
    data object Idle : LinkState
    data object Loading : LinkState
    data class Ready(val link: LinkCode) : LinkState
    data class Failed(val error: ApiError) : LinkState
}

class WhatsAppLink(private val scope: CoroutineScope, private val sessions: SessionRepository) {
    private val _state = MutableStateFlow<LinkState>(LinkState.Idle)
    val state: StateFlow<LinkState> = _state.asStateFlow()

    private val _opens = Channel<String>(Channel.BUFFERED)

    /** wa.me links to open, one for each code asked for. */
    val opens = _opens.receiveAsFlow()

    /** Asks the server for a link code, then sends its wa.me link to [opens]. */
    fun load() {
        if (_state.value == LinkState.Loading) return
        _state.value = LinkState.Loading
        scope.launch {
            when (val r = sessions.linkCode()) {
                is Outcome.Ok -> {
                    _state.value = LinkState.Ready(r.value)
                    _opens.trySend(r.value.waLink)
                }
                is Outcome.Fail -> _state.value = LinkState.Failed(r.error)
            }
        }
    }
}
