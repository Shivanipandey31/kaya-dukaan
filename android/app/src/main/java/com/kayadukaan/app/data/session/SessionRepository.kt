package com.kayadukaan.app.data.session

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.DeviceSession
import com.kayadukaan.app.data.api.KayaApi
import com.kayadukaan.app.data.api.Me
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StatusResponse
import com.kayadukaan.app.data.api.apiCall
import com.kayadukaan.app.data.api.apiCallNoContent
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map

/**
 * The logged-in session: made from a verified sign-up, and the account calls that need it
 * (/api/me, the devices list, logout).
 */
interface SessionRepository {
    val session: Flow<Session?>

    /** True while the server has no sessions API yet and this repository fakes it. */
    val mocked: Boolean

    suspend fun signIn(verified: StatusResponse): Outcome<Session>
    suspend fun me(): Outcome<Me>
    suspend fun devices(): Outcome<List<DeviceSession>>
    suspend fun removeDevice(id: String): Outcome<Unit>
    suspend fun logout(): Outcome<Unit>

    /** Forgets the session on this phone only, after the server said it is gone. */
    suspend fun forget()
}

private val notLoggedIn = Outcome.Fail(ApiError(401, ApiError.LOGIN, "not logged in"))

/** Talks to the sessions API from the contract. */
class HttpSessionRepository(
    private val api: () -> KayaApi,
    private val store: SessionStore,
    private val device: String,
    private val now: () -> Long = System::currentTimeMillis,
    private val beforeLogout: suspend () -> Unit = {},
) : SessionRepository {
    /** A session made up by a mock build is not one the server knows, so it means signed out here. */
    override val session: Flow<Session?> = store.session.map { s -> s?.takeUnless { it.mock } }
    override val mocked = false

    /** Only the first verified answer carries the session; one without it cannot sign in. */
    override suspend fun signIn(verified: StatusResponse): Outcome<Session> {
        val token = verified.session?.takeIf { it.isNotBlank() }
        if (verified.status != StatusResponse.VERIFIED || verified.shopId <= 0 || token == null) {
            return Outcome.Fail(ApiError(0, ApiError.NO_SESSION, "the server sent no session"))
        }
        val s = Session(token, verified.shopId, verified.memberId, verified.role, device, now(), mock = false)
        store.save(s)
        return Outcome.Ok(s)
    }

    override suspend fun me() = apiCall { api().me() }
    override suspend fun devices() = apiCall { api().sessions() }
    override suspend fun removeDevice(id: String) = apiCallNoContent { api().removeSession(id) }

    override suspend fun logout(): Outcome<Unit> {
        beforeLogout()
        val r = apiCallNoContent { api().logout() }
        store.clear()
        return if (r is Outcome.Fail && r.error.isLoggedOut) Outcome.Ok(Unit) else r
    }

    override suspend fun forget() = store.clear()
}

/**
 * Stands in for the sessions API until it lands: the sign-up still runs for real, and the
 * session is made up on the phone from the verified status. Other devices are kept in memory.
 */
class MockSessionRepository(
    private val store: SessionStore,
    private val device: String,
    private val now: () -> Long = System::currentTimeMillis,
    private val newToken: () -> String = { "mock-" + java.util.UUID.randomUUID() },
) : SessionRepository {
    override val session = store.session
    override val mocked = true

    private val others = mutableListOf<DeviceSession>()

    override suspend fun signIn(verified: StatusResponse): Outcome<Session> {
        if (verified.status != StatusResponse.VERIFIED || verified.shopId <= 0) {
            return Outcome.Fail(ApiError(0, "not_verified", "sign-up is not verified"))
        }
        val s = Session(
            token = verified.session ?: newToken(),
            shopId = verified.shopId,
            memberId = verified.memberId,
            role = verified.role.ifEmpty { "owner" },
            device = device,
            createdAt = now(),
            mock = true,
        )
        store.save(s)
        return Outcome.Ok(s)
    }

    override suspend fun me(): Outcome<Me> {
        val s = store.session.first() ?: return notLoggedIn
        return Outcome.Ok(Me(shopId = s.shopId, memberId = s.memberId, role = s.role))
    }

    override suspend fun devices(): Outcome<List<DeviceSession>> {
        val s = store.session.first() ?: return notLoggedIn
        val at = java.time.Instant.ofEpochMilli(s.createdAt).toString()
        val me = DeviceSession(id = CURRENT_ID, client = "app", device = s.device, createdAt = at, lastSeen = java.time.Instant.ofEpochMilli(now()).toString(), current = true)
        return Outcome.Ok(listOf(me) + others)
    }

    override suspend fun removeDevice(id: String): Outcome<Unit> {
        store.session.first() ?: return notLoggedIn
        if (id == CURRENT_ID) return logout()
        return if (others.removeAll { it.id == id }) Outcome.Ok(Unit) else Outcome.Fail(ApiError(404, "no_session"))
    }

    override suspend fun logout(): Outcome<Unit> {
        store.clear()
        others.clear()
        return Outcome.Ok(Unit)
    }

    override suspend fun forget() = store.clear()

    /** Lets a test or a demo show more than one device. */
    fun addOtherDevice(d: DeviceSession) {
        others += d.copy(current = false)
    }

    companion object {
        const val CURRENT_ID = "this-device"
    }
}
