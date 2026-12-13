package com.kayadukaan.app.data.api

import kotlinx.coroutines.CancellationException
import retrofit2.HttpException
import retrofit2.Response
import java.io.IOException

sealed interface Outcome<out T> {
    data class Ok<T>(val value: T) : Outcome<T>
    data class Fail(val error: ApiError) : Outcome<Nothing>
}

/** [name] is the customer a phone_saved answer names. */
data class ApiError(val status: Int, val code: String, val message: String? = null, val name: String? = null) {
    val isNetwork get() = code == NETWORK
    val isLoggedOut get() = status == 401

    companion object {
        const val NETWORK = "network"
        const val BAD_PHONE = "bad_phone"
        const val TOO_MANY = "too_many"
        const val WHATSAPP_OFF = "whatsapp_off"
        const val BAD_TOKEN = "bad_token"
        const val LOGIN = "login"
        const val NOT_YOUR_SHOP = "not_your_shop"
        const val KEY_NOT_SET = "key_not_set"
        const val NO_SESSION = "no_session"
        const val MEMBER_PHONE = "member_phone"
        const val OWNER_ONLY = "owner_only"
        const val PHONE_SAVED = "phone_saved"

        fun from(status: Int, body: String?): ApiError {
            val parsed = body?.takeIf { it.isNotBlank() }?.let {
                runCatching { KayaJson.decodeFromString(ApiErrorBody.serializer(), it) }.getOrNull()
            }
            val code = parsed?.error?.takeIf { it.isNotEmpty() } ?: "http_$status"
            return ApiError(status, code, parsed?.message, parsed?.name)
        }
    }
}

suspend fun <T> apiCall(block: suspend () -> T): Outcome<T> = try {
    Outcome.Ok(block())
} catch (e: CancellationException) {
    throw e
} catch (e: HttpException) {
    Outcome.Fail(ApiError.from(e.code(), e.response()?.errorBody()?.string()))
} catch (e: IOException) {
    Outcome.Fail(ApiError(0, ApiError.NETWORK, e.message))
} catch (e: kotlinx.serialization.SerializationException) {
    Outcome.Fail(ApiError(0, "bad_response", e.message))
}

suspend fun apiCallNoContent(block: suspend () -> Response<Unit>): Outcome<Unit> = when (val r = apiCall(block)) {
    is Outcome.Fail -> r
    is Outcome.Ok -> if (r.value.isSuccessful) {
        Outcome.Ok(Unit)
    } else {
        Outcome.Fail(ApiError.from(r.value.code(), r.value.errorBody()?.string()))
    }
}
