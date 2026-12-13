package com.kayadukaan.app.ui.login

import com.kayadukaan.app.data.api.OtpStartResponse
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.SignedIn
import com.kayadukaan.app.data.auth.AuthRepository
import kotlinx.coroutines.CompletableDeferred

class FakeAuth : AuthRepository {
    val starts = mutableListOf<Pair<String, String>>()
    val verifies = mutableListOf<Pair<String, String>>()
    var startResults = ArrayDeque<Outcome<OtpStartResponse>>()
    var verifyResults = ArrayDeque<Outcome<SignedIn>>()

    /** When set, verify calls wait for it, so a test can hold one in flight. */
    var gate: CompletableDeferred<Unit>? = null

    override suspend fun start(phone: String, lang: String): Outcome<OtpStartResponse> {
        starts += phone to lang
        return startResults.removeFirstOrNull() ?: Outcome.Ok(OtpStartResponse(sent = true, phone = "91$phone", resendAfter = 60))
    }

    override suspend fun verify(phone: String, code: String): Outcome<SignedIn> {
        verifies += phone to code
        gate?.await()
        return verifyResults.removeFirstOrNull() ?: Outcome.Ok(signedIn())
    }

    companion object {
        fun signedIn(role: String = "owner", new: Boolean = false, link: Boolean = false) =
            SignedIn(signedIn = true, shopId = 7, memberId = 9, role = role, new = new, linkWhatsApp = link, session = "sess")
    }
}
