package com.kayadukaan.app.push

import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import com.kayadukaan.app.data.session.FakeSessionStore
import com.kayadukaan.app.data.session.Session
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

class PushRegistrarTest {
    private val server = MockWebServer()
    private val store = FakeSessionStore()
    private var phoneToken: String? = "fcm-token-1"
    private var loggedOut = 0
    private lateinit var push: PushRegistrar

    private val signedIn = Session("real-token", 12, 34, "owner", "Pixel 7", 1_000L, mock = false)

    @Before
    fun setUp() {
        server.start()
        val client = baseClient(AuthInterceptor({ store.session.value?.takeUnless { it.mock }?.token }, { loggedOut++ }))
        val api = kayaApi(server.url("/").toString(), client)
        push = PushRegistrar({ api }, store.session) { phoneToken }
    }

    @After
    fun tearDown() = server.shutdown()

    private fun failCode(r: Outcome<Unit>) = (r as Outcome.Fail).error.code

    @Test
    fun registersThePhonesTokenWithTheSession() = runTest {
        store.save(signedIn)
        server.enqueue(MockResponse().setResponseCode(204))
        assertTrue(push.register() is Outcome.Ok)
        val req = server.takeRequest()
        assertEquals("POST", req.method)
        assertEquals("/api/push/token", req.path)
        assertEquals("Bearer real-token", req.getHeader("Authorization"))
        assertEquals("""{"token":"fcm-token-1","platform":"android","shop_id":12}""", req.body.readUtf8())
    }

    @Test
    fun aNewTokenFromFirebaseIsSentAsItIs() = runTest {
        store.save(signedIn)
        server.enqueue(MockResponse().setResponseCode(204))
        assertTrue(push.register("fcm-token-2") is Outcome.Ok)
        assertTrue(server.takeRequest().body.readUtf8().contains("\"token\":\"fcm-token-2\""))
    }

    @Test
    fun nothingIsSentWhenSignedOutOrWithAMockSession() = runTest {
        assertEquals(PushRegistrar.NOT_SIGNED_IN, failCode(push.register("fcm-token-2")))
        assertEquals(PushRegistrar.NOT_SIGNED_IN, failCode(push.unregister()))
        store.save(signedIn.copy(token = "mock-1", mock = true))
        assertEquals(PushRegistrar.NOT_SIGNED_IN, failCode(push.register()))
        assertEquals(0, server.requestCount)
    }

    @Test
    fun nothingIsSentWhenPushIsOffInThisBuild() = runTest {
        store.save(signedIn)
        phoneToken = null
        assertEquals(PushRegistrar.PUSH_OFF, failCode(push.register()))
        assertEquals(0, server.requestCount)
    }

    @Test
    fun unregisterDeletesTheTokenForThisSession() = runTest {
        store.save(signedIn)
        server.enqueue(MockResponse().setResponseCode(204))
        assertTrue(push.unregister() is Outcome.Ok)
        val req = server.takeRequest()
        assertEquals("DELETE", req.method)
        assertEquals("/api/push/token", req.path)
        assertEquals("Bearer real-token", req.getHeader("Authorization"))
    }

    @Test
    fun aRefusedRegistrationIsReportedAndAGoneSessionSignsOut() = runTest {
        store.save(signedIn)
        server.enqueue(MockResponse().setResponseCode(403).setBody("""{"error":"not_your_shop"}"""))
        assertEquals("not_your_shop", failCode(push.register()))
        server.enqueue(MockResponse().setResponseCode(401).setBody("""{"error":"login"}"""))
        assertEquals("login", failCode(push.register()))
        assertEquals(1, loggedOut)
    }

    @Test
    fun noServerIsANetworkFailureNotACrash() = runTest {
        store.save(signedIn)
        server.shutdown()
        assertTrue((push.register() as Outcome.Fail).error.isNetwork)
    }

    @Test
    fun onlyKnownScreensOpenFromANotification() {
        assertEquals(PushTarget.HOME, PushTarget.screen("home"))
        assertEquals(null, PushTarget.screen("settings/../admin"))
        assertEquals(null, PushTarget.screen(null))
    }
}
