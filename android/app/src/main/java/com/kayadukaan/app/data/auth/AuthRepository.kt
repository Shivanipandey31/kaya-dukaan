package com.kayadukaan.app.data.auth

import com.kayadukaan.app.data.api.KayaApi
import com.kayadukaan.app.data.api.OtpStartRequest
import com.kayadukaan.app.data.api.OtpStartResponse
import com.kayadukaan.app.data.api.OtpVerifyRequest
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.SignedIn
import com.kayadukaan.app.data.api.apiCall

/** Signing in: Kaya sends a code to the number on WhatsApp, and the code typed here signs in. */
interface AuthRepository {
    suspend fun start(phone: String, lang: String): Outcome<OtpStartResponse>
    suspend fun verify(phone: String, code: String): Outcome<SignedIn>
}

class HttpAuthRepository(
    private val api: () -> KayaApi,
    private val device: String,
) : AuthRepository {
    override suspend fun start(phone: String, lang: String) =
        apiCall { api().otpStart(OtpStartRequest(phone, lang)) }

    override suspend fun verify(phone: String, code: String) =
        apiCall { api().otpVerify(OtpVerifyRequest(phone = phone, code = code, client = "app", device = device)) }
}
