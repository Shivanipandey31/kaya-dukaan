package com.kayadukaan.app.push

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.KayaApi
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.PushTokenRequest
import com.kayadukaan.app.data.api.apiCallNoContent
import com.kayadukaan.app.data.session.Session
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first

/**
 * Tells the server which phone to notify for the signed-in session. The server keeps the token only
 * while that session lives, so logging out anywhere stops the notifications too.
 */
class PushRegistrar(
    private val api: () -> KayaApi,
    private val session: Flow<Session?>,
    private val phoneToken: suspend () -> String?,
) {
    /** Sends the phone's token, or [fresh] when Firebase just gave a new one. */
    suspend fun register(fresh: String? = null): Outcome<Unit> {
        val s = session.first()?.takeUnless { it.mock } ?: return notSignedIn
        val token = fresh?.takeIf { it.isNotBlank() } ?: phoneToken() ?: return pushOff
        return apiCallNoContent { api().registerPush(PushTokenRequest(token, shopId = s.shopId)) }
    }

    suspend fun unregister(): Outcome<Unit> {
        session.first()?.takeUnless { it.mock } ?: return notSignedIn
        return apiCallNoContent { api().unregisterPush() }
    }

    companion object {
        const val NOT_SIGNED_IN = "not_signed_in"
        const val PUSH_OFF = "push_off"
        private val notSignedIn = Outcome.Fail(ApiError(0, NOT_SIGNED_IN))
        private val pushOff = Outcome.Fail(ApiError(0, PUSH_OFF))
    }
}
