package com.kayadukaan.app.data.session

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.SignedIn
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

class HttpSessionRepositoryTest {
    private val server = MockWebServer()
    private val store = FakeSessionStore()
    private var loggedOut = 0
    private lateinit var repo: HttpSessionRepository

    private val first = SignedIn(signedIn = true, shopId = 12, memberId = 34, role = "owner", new = true, session = "real-token")

    @Before
    fun setUp() {
        server.start()
        val client = baseClient(AuthInterceptor({ store.session.value?.token }, { loggedOut++ }))
        val api = kayaApi(server.url("/").toString(), client)
        repo = HttpSessionRepository({ api }, store, device = "Pixel 7", now = { 5_000L })
    }

    @After
    fun tearDown() = server.shutdown()

    private fun json(code: Int, body: String) = MockResponse().setResponseCode(code).setHeader("Content-Type", "application/json").setBody(body)

    @Test
    fun isNotMocked() {
        assertFalse(repo.mocked)
    }

    @Test
    fun signInKeepsTheSessionFromTheRightCode() = runTest {
        val s = (repo.signIn(first) as Outcome.Ok).value
        assertEquals(Session("real-token", 12, 34, "owner", "Pixel 7", 5_000L, mock = false), s)
        assertEquals(s, store.session.value)
    }

    @Test
    fun aSignInWithoutASessionSavesNothing() = runTest {
        for (later in listOf(first.copy(session = null), first.copy(session = ""))) {
            val r = repo.signIn(later)
            assertEquals(ApiError.NO_SESSION, (r as Outcome.Fail).error.code)
            assertNull(store.session.value)
        }
    }

    @Test
    fun signInRefusesAnAnswerThatIsNotSignedIn() = runTest {
        assertTrue(repo.signIn(first.copy(signedIn = false)) is Outcome.Fail)
        assertTrue(repo.signIn(first.copy(shopId = 0)) is Outcome.Fail)
        assertNull(store.session.value)
    }

    @Test
    fun meSendsTheBearerToken() = runTest {
        repo.signIn(first)
        server.enqueue(
            json(
                200,
                """{"shop_id":12,"member_id":34,"role":"owner","session_id":901,"shop_name":"Sharma Kirana","owner_name":"Ramesh","lang":"ta","onboarded":true}""",
            ),
        )
        val me = (repo.me() as Outcome.Ok).value
        assertEquals(901L, me.sessionId)
        val req = server.takeRequest()
        assertEquals("the shop open on the phone", "/api/me?shop=12", req.path)
        assertEquals("Bearer real-token", req.getHeader("Authorization"))
    }

    @Test
    fun aGoneSessionIsReportedAsLoggedOut() = runTest {
        repo.signIn(first)
        server.enqueue(json(401, """{"error":"login","message":"sign in first"}"""))
        val r = repo.me()
        assertTrue((r as Outcome.Fail).error.isLoggedOut)
        assertEquals(1, loggedOut)
    }

    @Test
    fun devicesListAndRemoveOne() = runTest {
        repo.signIn(first)
        server.enqueue(
            json(
                200,
                """[{"id":901,"shop_id":12,"member_id":34,"role":"owner","client":"app","device":"Pixel 7","created_at":"2026-12-01T10:00:00Z",
                     "last_seen":"2026-12-12T09:00:00Z","expires_at":"2027-02-10T09:00:00Z","current":true},
                    {"id":902,"shop_id":12,"member_id":34,"role":"owner","client":"web","device":"","created_at":"2026-12-02T10:00:00Z",
                     "last_seen":"2026-12-11T09:00:00Z","expires_at":"2027-02-09T09:00:00Z","current":false}]""",
            ),
        )
        server.enqueue(MockResponse().setResponseCode(204))
        val list = (repo.devices() as Outcome.Ok).value
        assertEquals("902", list.single { !it.current }.id)
        assertTrue(repo.removeDevice("902") is Outcome.Ok)
        server.takeRequest()
        val del = server.takeRequest()
        assertEquals("DELETE", del.method)
        assertEquals("/api/auth/sessions/902?shop=12", del.path)
        assertEquals("Bearer real-token", del.getHeader("Authorization"))
    }

    @Test
    fun logoutEndsTheSessionOnTheServerAndForgetsIt() = runTest {
        repo.signIn(first)
        server.enqueue(MockResponse().setResponseCode(204))
        assertTrue(repo.logout() is Outcome.Ok)
        val req = server.takeRequest()
        assertEquals("POST", req.method)
        assertEquals("/api/auth/logout", req.path)
        assertEquals("Bearer real-token", req.getHeader("Authorization"))
        assertNull(store.session.value)
    }

    @Test
    fun logoutDropsThePushTokenFirstWhileTheSessionStillWorks() = runTest {
        val client = baseClient(AuthInterceptor({ store.session.value?.token }, { loggedOut++ }))
        val api = kayaApi(server.url("/").toString(), client)
        val steps = mutableListOf<String>()
        val withPush = HttpSessionRepository({ api }, store, "Pixel 7", { 5_000L }, beforeLogout = {
            steps += "push:" + store.session.value?.token
        })
        withPush.signIn(first)
        server.enqueue(MockResponse().setResponseCode(204))
        assertTrue(withPush.logout() is Outcome.Ok)
        assertEquals(listOf("push:real-token"), steps)
        assertEquals("/api/auth/logout", server.takeRequest().path)
        assertNull(store.session.value)
    }

    @Test
    fun logoutOfAnAlreadyGoneSessionStillForgetsIt() = runTest {
        repo.signIn(first)
        server.enqueue(json(401, """{"error":"login"}"""))
        assertTrue(repo.logout() is Outcome.Ok)
        assertNull(store.session.value)
    }

    @Test
    fun logoutWithoutTheServerStillForgetsItHere() = runTest {
        repo.signIn(first)
        server.shutdown()
        assertTrue(repo.logout() is Outcome.Fail)
        assertNull(store.session.value)
    }

    @Test
    fun aSessionFromAMockBuildCountsAsSignedOut() = runTest {
        store.save(Session("mock-1", 12, 34, "owner", "Pixel 7", 1_000L, mock = true))
        assertNull(repo.session.first())
        repo.signIn(first)
        assertEquals("real-token", repo.session.first()?.token)
    }

    @Test
    fun linkCodeIsAskedWithTheSession() = runTest {
        repo.signIn(first)
        server.enqueue(
            json(
                200,
                """{"code":"KAYA-7Q4M2X","message":"Hi Kaya 🙏 My link code: KAYA-7Q4M2X","wa_link":"https://wa.me/919800000001?text=Hi",
                   "kaya_number":"919800000001","expires_at":"2026-12-12T10:25:00Z"}""",
            ),
        )
        val c = (repo.linkCode() as Outcome.Ok).value
        assertEquals("https://wa.me/919800000001?text=Hi", c.waLink)
        val req = server.takeRequest()
        assertEquals("POST", req.method)
        assertEquals("/api/auth/whatsapp/link-code?shop=12", req.path)
        assertEquals("Bearer real-token", req.getHeader("Authorization"))
    }

    @Test
    fun linkCodeErrorsFromTheContract() = runTest {
        repo.signIn(first)
        server.enqueue(json(403, """{"error":"owner_only"}"""))
        server.enqueue(json(503, """{"error":"whatsapp_off"}"""))
        server.enqueue(json(429, """{"error":"too_many"}"""))
        assertEquals(ApiError.OWNER_ONLY, (repo.linkCode() as Outcome.Fail).error.code)
        assertEquals(ApiError.WHATSAPP_OFF, (repo.linkCode() as Outcome.Fail).error.code)
        assertEquals(ApiError.TOO_MANY, (repo.linkCode() as Outcome.Fail).error.code)
        assertEquals(0, loggedOut)
    }

    @Test
    fun unlinkDeletesTheLinkAndSaysWhenNoneIsLinked() = runTest {
        repo.signIn(first)
        server.enqueue(MockResponse().setResponseCode(204))
        server.enqueue(json(404, """{"error":"not_linked"}"""))
        assertTrue(repo.unlinkWhatsApp() is Outcome.Ok)
        val req = server.takeRequest()
        assertEquals("DELETE", req.method)
        assertEquals("/api/auth/whatsapp/link?shop=12", req.path)
        assertEquals(ApiError.NOT_LINKED, (repo.unlinkWhatsApp() as Outcome.Fail).error.code)
    }

    @Test
    fun meReadsTheLinkedWhatsApp() = runTest {
        repo.signIn(first)
        server.enqueue(json(200, """{"shop_id":12,"role":"owner","whatsapp_chatted":false,"whatsapp_linked":"0061"}"""))
        assertEquals("0061", (repo.me() as Outcome.Ok).value.whatsappLinked)
    }
}
