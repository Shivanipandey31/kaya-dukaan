package com.kayadukaan.app.ui.login

import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StartResponse
import com.kayadukaan.app.data.api.StatusResponse
import com.kayadukaan.app.data.auth.AuthRepository
import kotlinx.coroutines.CompletableDeferred

class FakeAuth : AuthRepository {
    val starts = mutableListOf<Pair<String, String>>()
    val polls = mutableListOf<String>()
    var startResults = ArrayDeque<Outcome<StartResponse>>()
    var status: Outcome<StatusResponse> = Outcome.Ok(StatusResponse(StatusResponse.WAITING))

    /** When set, status calls wait for it, so a test can hold one in flight. */
    var gate: CompletableDeferred<Unit>? = null

    override suspend fun start(phone: String, lang: String): Outcome<StartResponse> {
        starts += phone to lang
        return startResults.removeFirstOrNull() ?: Outcome.Ok(started(starts.size))
    }

    override suspend fun status(token: String): Outcome<StatusResponse> {
        polls += token
        gate?.await()
        return status
    }

    companion object {
        fun started(n: Int) = StartResponse(
            token = "token-$n",
            code = "48291$n",
            phone = "919812345678",
            expiresAt = "not a time",
            kayaNumber = "919800000001",
            message = "KAYA 48291$n",
            waLink = "https://wa.me/919800000001?text=KAYA%2048291$n",
        )
    }
}
