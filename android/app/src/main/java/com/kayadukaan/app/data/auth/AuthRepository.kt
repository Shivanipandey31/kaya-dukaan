package com.kayadukaan.app.data.auth

import com.kayadukaan.app.data.api.KayaApi
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StartRequest
import com.kayadukaan.app.data.api.StartResponse
import com.kayadukaan.app.data.api.StatusRequest
import com.kayadukaan.app.data.api.StatusResponse
import com.kayadukaan.app.data.api.apiCall

/** WhatsApp sign-up: ask for a code, then ask whether it has arrived on WhatsApp. */
interface AuthRepository {
    suspend fun start(phone: String, lang: String): Outcome<StartResponse>
    suspend fun status(token: String): Outcome<StatusResponse>
}

class HttpAuthRepository(
    private val api: () -> KayaApi,
    private val device: String,
) : AuthRepository {
    override suspend fun start(phone: String, lang: String) =
        apiCall { api().start(StartRequest(phone, lang)) }

    override suspend fun status(token: String) =
        apiCall { api().status(StatusRequest(token = token, client = "app", device = device)) }
}
