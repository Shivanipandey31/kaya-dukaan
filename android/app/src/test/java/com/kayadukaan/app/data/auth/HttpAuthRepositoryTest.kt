package com.kayadukaan.app.data.auth

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StatusResponse
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

class HttpAuthRepositoryTest {
    private val server = MockWebServer()
    private var loggedOut = 0
    private var token: String? = null
    private lateinit var repo: HttpAuthRepository

    @Before
    fun setUp() {
        server.start()
        val client = baseClient(AuthInterceptor({ token }, { loggedOut++ }))
        val api = kayaApi(server.url("/").toString(), client)
        repo = HttpAuthRepository({ api }, device = "Pixel 7")
    }

    @After
    fun tearDown() = server.shutdown()

    private fun json(code: Int, body: String) = MockResponse().setResponseCode(code).setHeader("Content-Type", "application/json").setBody(body)

    @Test
    fun startPostsPhoneAndLang() = runTest {
        server.enqueue(
            json(
                200,
                """{"token":"t","code":"111222","phone":"919812345678","expires_at":"2026-12-12T10:10:00Z","kaya_number":"919800000001",
                   "message":"KAYA 111222","wa_link":"https://wa.me/919800000001?text=KAYA%20111222"}""",
            ),
        )
        val r = repo.start("9812345678", "hi")
        assertEquals("t", (r as Outcome.Ok).value.token)
        val req = server.takeRequest()
        assertEquals("POST", req.method)
        assertEquals("/api/auth/whatsapp/start", req.path)
        assertEquals("""{"phone":"9812345678","lang":"hi"}""", req.body.readUtf8())
        assertNull(req.getHeader("Authorization"))
    }

    @Test
    fun startSendsTamil() = runTest {
        server.enqueue(
            json(
                200,
                """{"token":"t","code":"111222","phone":"919812345678","expires_at":"2026-12-12T10:10:00Z","kaya_number":"919800000001",
                   "message":"KAYA 111222","wa_link":"https://wa.me/919800000001?text=KAYA%20111222","wa_qr":"data:image/png;base64,AAAA"}""",
            ),
        )
        assertTrue(repo.start("9812345678", "ta") is Outcome.Ok)
        assertEquals("""{"phone":"9812345678","lang":"ta"}""", server.takeRequest().body.readUtf8())
    }

    @Test
    fun startErrorsFromTheContract() = runTest {
        server.enqueue(json(400, """{"error":"bad_phone","message":"phone must be an Indian mobile number"}"""))
        server.enqueue(json(429, """{"error":"too_many","message":"later"}"""))
        server.enqueue(json(503, """{"error":"whatsapp_off","message":"off"}"""))
        assertEquals(ApiError.BAD_PHONE, (repo.start("1", "en") as Outcome.Fail).error.code)
        assertEquals(ApiError.TOO_MANY, (repo.start("1", "en") as Outcome.Fail).error.code)
        assertEquals(ApiError.WHATSAPP_OFF, (repo.start("1", "en") as Outcome.Fail).error.code)
    }

    @Test
    fun networkFailureIsANetworkError() = runTest {
        server.shutdown()
        assertTrue((repo.start("9812345678", "en") as Outcome.Fail).error.isNetwork)
    }

    @Test
    fun statusSendsTheClientAndDevice() = runTest {
        server.enqueue(json(200, """{"status":"verified","shop_id":5,"member_id":6,"role":"owner","new":true}"""))
        val r = repo.status("t")
        assertEquals(StatusResponse(StatusResponse.VERIFIED, 5, 6, "owner", true), (r as Outcome.Ok).value)
        val req = server.takeRequest()
        assertEquals("/api/auth/whatsapp/status", req.path)
        assertEquals("""{"token":"t","client":"app","device":"Pixel 7"}""", req.body.readUtf8())
    }

    @Test
    fun loggedInCallsCarryTheBearerAndA401LogsOut() = runTest {
        token = "sess"
        server.enqueue(json(200, """{"status":"waiting"}"""))
        repo.status("t")
        assertEquals("Bearer sess", server.takeRequest().getHeader("Authorization"))
        assertEquals("a 401 from sign-up itself is not a logout", 0, loggedOut)

        server.enqueue(json(401, """{"error":"login"}"""))
        val client = baseClient(AuthInterceptor({ token }, { loggedOut++ }))
        val r = com.kayadukaan.app.data.api.apiCall { kayaApi(server.url("/").toString(), client).me() }
        assertEquals(ApiError.LOGIN, (r as Outcome.Fail).error.code)
        assertEquals(1, loggedOut)
    }
}
