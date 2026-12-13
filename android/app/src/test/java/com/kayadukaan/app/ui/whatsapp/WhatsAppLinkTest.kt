package com.kayadukaan.app.ui.whatsapp

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.SignedIn
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import com.kayadukaan.app.data.session.FakeSessionStore
import com.kayadukaan.app.data.session.HttpSessionRepository
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.withTimeout

class WhatsAppLinkTest {
    private val server = MockWebServer()
    private val store = FakeSessionStore()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private lateinit var link: WhatsAppLink

    @Before
    fun setUp() = runBlocking {
        server.start()
        val client = baseClient(AuthInterceptor({ store.session.value?.token }, {}))
        val api = kayaApi(server.url("/").toString(), client)
        val sessions = HttpSessionRepository({ api }, store, device = "Pixel 7")
        sessions.signIn(SignedIn(signedIn = true, shopId = 12, memberId = 34, role = "owner", session = "real-token"))
        link = WhatsAppLink(scope, sessions)
    }

    @After
    fun tearDown() {
        scope.cancel()
        server.shutdown()
    }

    private fun json(code: Int, body: String) = MockResponse().setResponseCode(code).setHeader("Content-Type", "application/json").setBody(body)

    @Test
    fun eachTapAsksForAFreshCodeAndOpensItsLink() = runBlocking {
        server.enqueue(json(200, """{"code":"KAYA-7Q4M2X","wa_link":"https://wa.me/919800000001?text=one"}"""))
        server.enqueue(json(200, """{"code":"KAYA-8R5N3Y","wa_link":"https://wa.me/919800000001?text=two"}"""))
        link.load()
        assertEquals("https://wa.me/919800000001?text=one", withTimeout(5_000) { link.opens.first() })
        withTimeout(5_000) { while (link.state.value !is LinkState.Ready) kotlinx.coroutines.delay(10) }
        link.load()
        assertEquals("https://wa.me/919800000001?text=two", withTimeout(5_000) { link.opens.first() })
        assertEquals(2, server.requestCount)
        assertEquals("Bearer real-token", server.takeRequest().getHeader("Authorization"))
    }

    @Test
    fun aRefusedCodeIsKeptForTheScreenAndOpensNothing() = runBlocking {
        server.enqueue(json(503, """{"error":"whatsapp_off"}"""))
        link.load()
        withTimeout(5_000) { while (link.state.value !is LinkState.Failed) kotlinx.coroutines.delay(10) }
        assertEquals(ApiError.WHATSAPP_OFF, (link.state.value as LinkState.Failed).error.code)
    }

    @Test
    fun aSecondTapWhileLoadingAsksOnce() = runBlocking {
        server.enqueue(json(200, """{"code":"KAYA-7Q4M2X","wa_link":"https://wa.me/919800000001?text=one"}""").setBodyDelay(300, java.util.concurrent.TimeUnit.MILLISECONDS))
        link.load()
        link.load()
        withTimeout(5_000) { link.opens.first() }
        assertEquals(1, server.requestCount)
        assertTrue(link.state.value is LinkState.Ready)
    }
}
