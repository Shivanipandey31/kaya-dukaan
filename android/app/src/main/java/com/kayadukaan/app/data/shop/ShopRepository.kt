package com.kayadukaan.app.data.shop

import com.kayadukaan.app.data.api.KayaApi
import com.kayadukaan.app.data.api.LangRequest
import com.kayadukaan.app.data.api.NeedPhone
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.PhoneRequest
import com.kayadukaan.app.data.api.ProposeRequest
import com.kayadukaan.app.data.api.SayRequest
import com.kayadukaan.app.data.api.SayResponse
import com.kayadukaan.app.data.api.ServerConfig
import com.kayadukaan.app.data.api.ShopState
import com.kayadukaan.app.data.api.apiCall
import com.kayadukaan.app.data.api.apiCallNoContent
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.MultipartBody
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.RequestBody.Companion.toRequestBody
import java.io.File

class ShopRepository(private val api: () -> KayaApi) {
    suspend fun state(shopId: Long): Outcome<ShopState> = apiCall { api().state(shopId) }

    suspend fun config(): Outcome<ServerConfig> = apiCall { api().config() }

    suspend fun say(shopId: Long, text: String, lang: String): Outcome<SayResponse> =
        apiCall { api().say(shopId, SayRequest(text = text, lang = lang)) }

    /** Sends a recorded voice note the way the dashboard does: an "audio" file and a "lang" field. */
    suspend fun voice(shopId: Long, file: File, mime: String, lang: String): Outcome<SayResponse> = apiCall {
        val part = MultipartBody.Part.createFormData("audio", file.name, file.asRequestBody(mime.toMediaType()))
        api().voice(shopId, part, lang.toRequestBody("text/plain".toMediaType()))
    }

    suspend fun setLang(shopId: Long, lang: String): Outcome<Unit> =
        apiCallNoContent { api().setLang(shopId, LangRequest(lang)) }

    /**
     * Saves the one number the owner confirmed for a customer; the answer is its last four digits.
     * A number another customer has fails with phone_saved until [shared] says the owner agreed.
     */
    suspend fun setCustomerPhone(shopId: Long, customerId: Long, phone: String, shared: Boolean = false): Outcome<String> =
        apiCall { api().setCustomerPhone(shopId, customerId, PhoneRequest(phone, shared)).phone }

    suspend fun clearCustomerPhone(shopId: Long, customerId: Long): Outcome<Unit> =
        apiCall {
            api().clearCustomerPhone(shopId, customerId)
            Unit
        }

    /**
     * Hands Kaya the number picked for someone she could not message. She asks the owner in the
     * chat, with [contact] (the name on the phone) and the last four digits, and saves it only on haan.
     */
    suspend fun proposePhone(shopId: Long, need: NeedPhone, phone: String, contact: String, lang: String): Outcome<SayResponse> =
        apiCall { api().proposePhone(shopId, need.path, need.id, ProposeRequest(phone, contact, lang)) }
}
