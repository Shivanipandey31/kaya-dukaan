package com.kayadukaan.app.data.session

import kotlinx.coroutines.flow.Flow
import kotlinx.serialization.Serializable

@Serializable
data class Session(
    val token: String,
    val shopId: Long,
    val memberId: Long,
    val role: String,
    val device: String,
    val createdAt: Long,
    val mock: Boolean,
)

/** Where the logged-in session lives on the phone. */
interface SessionStore {
    val session: Flow<Session?>
    suspend fun save(session: Session)
    suspend fun clear()
}
