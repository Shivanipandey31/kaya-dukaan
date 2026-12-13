package com.kayadukaan.app.data.session

import com.kayadukaan.app.data.api.AddShopRequest
import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.DeviceSession
import com.kayadukaan.app.data.api.KayaApi
import com.kayadukaan.app.data.api.LinkCode
import com.kayadukaan.app.data.api.Me
import com.kayadukaan.app.data.api.MyShop
import com.kayadukaan.app.data.api.MyShops
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.SignedIn
import com.kayadukaan.app.data.api.apiCall
import com.kayadukaan.app.data.api.apiCallNoContent
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map

/**
 * The logged-in session: made from a right sign-in code, and the account calls that need it
 * (/api/me, the devices list, the owner's WhatsApp link, logout).
 */
interface SessionRepository {
    val session: Flow<Session?>

    /** True while the server has no sessions API yet and this repository fakes it. */
    val mocked: Boolean

    suspend fun signIn(signedIn: SignedIn): Outcome<Session>
    suspend fun me(): Outcome<Me>
    suspend fun devices(): Outcome<List<DeviceSession>>
    suspend fun removeDevice(id: String): Outcome<Unit>

    /** The owner's code for linking the WhatsApp they chat with Kaya from. */
    suspend fun linkCode(): Outcome<LinkCode>

    /** Unlinks the owner's linked WhatsApp, so Kaya chats on the sign-in number again. */
    suspend fun unlinkWhatsApp(): Outcome<Unit>
    suspend fun logout(): Outcome<Unit>

    /** Forgets the session on this phone only, after the server said it is gone. */
    suspend fun forget()

    /** Every shop the signed-in number is in. */
    suspend fun shops(): Outcome<MyShops>

    /** Makes a new shop the number owns; [open] it to use it. */
    suspend fun addShop(name: String): Outcome<MyShop>

    /** Opens [shop] on this phone, with the number's role there, until another is picked or logout. */
    suspend fun open(shop: MyShop)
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

    /** A sign-in without a session (a server that answered for the website) cannot sign in here. */
    override suspend fun signIn(signedIn: SignedIn): Outcome<Session> {
        val token = signedIn.session?.takeIf { it.isNotBlank() }
        if (!signedIn.signedIn || signedIn.shopId <= 0 || token == null) {
            return Outcome.Fail(ApiError(0, ApiError.NO_SESSION, "the server sent no session"))
        }
        val s = Session(token, signedIn.shopId, signedIn.memberId, signedIn.role, device, now(), mock = false)
        store.save(s)
        return Outcome.Ok(s)
    }

    /** The shop open on this phone, which the account calls name. */
    private suspend fun openShop(): Long? = store.session.first()?.shopId?.takeIf { it > 0 }

    override suspend fun me() = apiCall { api().me(openShop()) }
    override suspend fun devices() = apiCall { api().sessions(openShop()) }
    override suspend fun removeDevice(id: String) = apiCallNoContent { api().removeSession(id, openShop()) }
    override suspend fun linkCode() = apiCall { api().linkCode(openShop()) }
    override suspend fun unlinkWhatsApp() = apiCallNoContent { api().unlinkWhatsApp(openShop()) }
    override suspend fun shops() = apiCall { api().myShops() }
    override suspend fun addShop(name: String) = apiCall { api().addShop(AddShopRequest(name)) }

    override suspend fun open(shop: MyShop) {
        val s = store.session.first() ?: return
        store.save(s.copy(shopId = shop.id, memberId = if (shop.id == s.shopId) s.memberId else 0, role = shop.role, picked = true))
    }

    override suspend fun logout(): Outcome<Unit> {
        beforeLogout()
        val r = apiCallNoContent { api().logout() }
        store.clear()
        return if (r is Outcome.Fail && r.error.isLoggedOut) Outcome.Ok(Unit) else r
    }

    override suspend fun forget() = store.clear()
}

/**
 * Stands in for the sessions API until it lands: the sign-in code still runs for real, and the
 * session is made up on the phone from its answer. Other devices are kept in memory.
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

    override suspend fun signIn(signedIn: SignedIn): Outcome<Session> {
        if (!signedIn.signedIn || signedIn.shopId <= 0) {
            return Outcome.Fail(ApiError(0, "not_verified", "sign-in is not verified"))
        }
        val s = Session(
            token = signedIn.session ?: newToken(),
            shopId = signedIn.shopId,
            memberId = signedIn.memberId,
            role = signedIn.role.ifEmpty { "owner" },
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

    /** A made-up session is not one the server knows, so it cannot ask for a link code. */
    override suspend fun linkCode(): Outcome<LinkCode> = Outcome.Fail(ApiError(401, ApiError.LOGIN, "mock session"))

    override suspend fun unlinkWhatsApp(): Outcome<Unit> = Outcome.Fail(ApiError(401, ApiError.LOGIN, "mock session"))

    override suspend fun logout(): Outcome<Unit> {
        store.clear()
        others.clear()
        return Outcome.Ok(Unit)
    }

    override suspend fun forget() = store.clear()

    /** A made-up session has only the shop it signed in to. */
    override suspend fun shops(): Outcome<MyShops> {
        val s = store.session.first() ?: return notLoggedIn
        return Outcome.Ok(MyShops(listOf(MyShop(s.shopId, role = s.role)), owned = if (s.role == "owner") 1 else 0))
    }

    override suspend fun addShop(name: String): Outcome<MyShop> = Outcome.Fail(ApiError(401, ApiError.LOGIN, "mock session"))

    override suspend fun open(shop: MyShop) {
        val s = store.session.first() ?: return
        store.save(s.copy(shopId = shop.id, role = shop.role, picked = true))
    }

    /** Lets a test or a demo show more than one device. */
    fun addOtherDevice(d: DeviceSession) {
        others += d.copy(current = false)
    }

    companion object {
        const val CURRENT_ID = "this-device"
    }
}
