package com.kayadukaan.app.data.api

import kotlinx.serialization.KSerializer
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import kotlinx.serialization.descriptors.PrimitiveKind
import kotlinx.serialization.descriptors.PrimitiveSerialDescriptor
import kotlinx.serialization.encoding.Decoder
import kotlinx.serialization.encoding.Encoder
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonDecoder
import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.jsonPrimitive

val KayaJson = Json {
    ignoreUnknownKeys = true
    coerceInputValues = true
    isLenient = true
    explicitNulls = false
    encodeDefaults = true
}

@Serializable
data class ApiErrorBody(
    val error: String = "",
    val message: String? = null,
    val name: String? = null,
)

@Serializable
data class PushTokenRequest(
    val token: String,
    val platform: String = "android",
    @SerialName("shop_id") val shopId: Long = 0,
)

@Serializable
data class StartRequest(val phone: String, val lang: String)

@Serializable
data class StartResponse(
    val token: String,
    val code: String,
    val phone: String,
    @SerialName("expires_at") val expiresAt: String,
    @SerialName("kaya_number") val kayaNumber: String,
    val message: String,
    @SerialName("wa_link") val waLink: String,
)

@Serializable
data class StatusRequest(
    val token: String,
    val client: String = "app",
    val device: String? = null,
)

@Serializable
data class StatusResponse(
    val status: String,
    @SerialName("shop_id") val shopId: Long = 0,
    @SerialName("member_id") val memberId: Long = 0,
    val role: String = "",
    val new: Boolean = false,
    val session: String? = null,
    @SerialName("signed_in") val signedIn: Boolean = false,
) {
    companion object {
        const val WAITING = "waiting"
        const val VERIFIED = "verified"
        const val EXPIRED = "expired"
    }
}

@Serializable
data class Me(
    @SerialName("shop_id") val shopId: Long,
    @SerialName("member_id") val memberId: Long = 0,
    val role: String = "",
    @SerialName("shop_name") val shopName: String = "",
    @SerialName("owner_name") val ownerName: String = "",
    val lang: String = "",
    val onboarded: Boolean = false,
    @SerialName("session_id") val sessionId: Long = 0,
)

@Serializable
data class DeviceSession(
    @Serializable(with = IdAsString::class) val id: String,
    val client: String = "",
    val device: String = "",
    val role: String = "",
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("last_seen") val lastSeen: String = "",
    val current: Boolean = false,
)

/** The server's ids are numbers; the app keeps them as text so the mock can use its own. */
object IdAsString : KSerializer<String> {
    override val descriptor = PrimitiveSerialDescriptor("IdAsString", PrimitiveKind.STRING)

    override fun deserialize(decoder: Decoder): String =
        (decoder as? JsonDecoder)?.decodeJsonElement()?.jsonPrimitive?.content ?: decoder.decodeString()

    override fun serialize(encoder: Encoder, value: String) = encoder.encodeString(value)
}

@Serializable
data class ServerConfig(
    val stt: String = "",
    val nlu: String = "",
    val tts: String = "",
    val keys: Keys = Keys(),
) {
    @Serializable
    data class Keys(val groq: Boolean = false, val elevenlabs: Boolean = false)
}

@Serializable
data class ShopState(
    val shop: Shop,
    val customers: List<Customer> = emptyList(),
    val entries: List<Entry> = emptyList(),
    val messages: List<Message> = emptyList(),
    val today: DaySummary = DaySummary(),
)

@Serializable
data class Shop(
    val id: Long,
    val name: String = "",
    val lang: String = "",
    val onboarded: Boolean = false,
    val paused: Boolean = false,
    @SerialName("is_demo") val isDemo: Boolean = false,
    @SerialName("owner_name") val ownerName: String = "",
)

@Serializable
data class Customer(
    val id: Long,
    val name: String,
    val aliases: List<String> = emptyList(),
    /** Only the last four digits, like "…0002"; empty when Kaya has no number for them. */
    val phone: String = "",
    val balance: Long = 0,
    @SerialName("last_payment") val lastPayment: String? = null,
    @SerialName("last_entry") val lastEntry: String? = null,
    val overdue: Boolean = false,
)

@Serializable
data class Writer(
    @SerialName("member_id") val memberId: Long = 0,
    val role: String = "",
    val name: String = "",
)

@Serializable
data class Entry(
    val id: Long,
    @SerialName("customer_id") val customerId: Long,
    @SerialName("customer_name") val customerName: String = "",
    val kind: String,
    val amount: Long,
    val items: String = "",
    val transcript: String = "",
    @SerialName("audio_id") val audioId: Long? = null,
    val source: String = "",
    @SerialName("created_at") val createdAt: String,
    @SerialName("undone_at") val undoneAt: String? = null,
    @SerialName("written_by") val writtenBy: Writer? = null,
) {
    val isCredit get() = kind == "credit"
}

@Serializable
data class Message(
    val id: Long,
    val role: String,
    val text: String = "",
    val speak: String = "",
    val lang: String = "",
    val source: String = "",
    val meta: JsonElement? = null,
    @SerialName("created_at") val createdAt: String,
    val member: Writer? = null,
) {
    val fromKaya get() = role == "kaya"
}

@Serializable
data class DaySummary(
    @SerialName("credit_given") val creditGiven: Long = 0,
    @SerialName("credit_count") val creditCount: Int = 0,
    @SerialName("payments_received") val paymentsReceived: Long = 0,
    @SerialName("payment_count") val paymentCount: Int = 0,
    val outstanding: Long = 0,
    @SerialName("customers_owing") val customersOwing: Int = 0,
    val overdue: List<Customer> = emptyList(),
)

@Serializable
data class SayRequest(
    val text: String,
    val lang: String,
    val source: String = "app",
)

@Serializable
data class SayResponse(
    val transcript: String = "",
    val engine: String = "",
    val reply: Reply? = null,
)

@Serializable
data class Reply(
    val text: String = "",
    val speak: String = "",
    val lang: String = "",
    val card: Card? = null,
    val options: List<String> = emptyList(),
    val saved: Boolean = false,
    /** Who Kaya could not message for want of a number; the app offers one from the phone's contacts. */
    @SerialName("need_phone") val needPhone: List<NeedPhone> = emptyList(),
)

@Serializable
data class NeedPhone(val kind: String, val id: Long, val name: String = "") {
    val path get() = if (kind == DISTRIBUTOR) "distributors" else "customers"

    companion object {
        const val CUSTOMER = "customer"
        const val DISTRIBUTOR = "distributor"
    }
}

@Serializable
data class ProposeRequest(val phone: String, val contact: String, val lang: String)

@Serializable
data class Card(val type: String, val data: JsonElement? = null)

@Serializable
data class LangRequest(val lang: String)

@Serializable
data class PhoneRequest(val phone: String, val shared: Boolean = false)

@Serializable
data class PhoneResponse(val id: Long = 0, val phone: String = "")

@Serializable
data class ServerEvent(
    val type: String,
    @SerialName("shop_id") val shopId: Long? = null,
)
