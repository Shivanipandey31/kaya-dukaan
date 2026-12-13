package com.kayadukaan.app.data.auth

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.Outcome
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
        server.enqueue(json(200, """{"sent":true,"phone":"919800000047","expires_at":"2026-12-12T10:10:00Z","resend_after":60}"""))
        val r = repo.start("9800000047", "ta")
        assertEquals(60L, (r as Outcome.Ok).value.resendAfter)
        val req = server.takeRequest()
        assertEquals("POST", req.method)
        assertEquals("/api/auth/otp/start", req.path)
        assertEquals("""{"phone":"9800000047","lang":"ta"}""", req.body.readUtf8())
        assertNull(req.getHeader("Authorization"))
    }

    @Test
    fun startErrorsFromTheContract() = runTest {
        server.enqueue(json(400, """{"error":"bad_phone","message":"phone must be an Indian mobile number"}"""))
        server.enqueue(json(429, """{"error":"wait","message":"later","retry_after":42}""").setHeader("Retry-After", "42"))
        server.enqueue(json(429, """{"error":"too_many","message":"later"}"""))
        server.enqueue(json(503, """{"error":"busy","message":"busy","retry_after":60}"""))
        server.enqueue(json(503, """{"error":"whatsapp_off","message":"off"}"""))
        server.enqueue(json(503, """{"error":"send_failed","message":"failed"}"""))
        assertEquals(ApiError.BAD_PHONE, (repo.start("1", "en") as Outcome.Fail).error.code)
        val wait = (repo.start("9800000047", "en") as Outcome.Fail).error
        assertEquals(ApiError.WAIT to 42L, wait.code to wait.retryAfter)
        assertEquals(ApiError.TOO_MANY, (repo.start("9800000047", "en") as Outcome.Fail).error.code)
        assertEquals(ApiError.BUSY, (repo.start("9800000047", "en") as Outcome.Fail).error.code)
        assertEquals(ApiError.WHATSAPP_OFF, (repo.start("9800000047", "en") as Outcome.Fail).error.code)
        assertEquals(ApiError.SEND_FAILED, (repo.start("9800000047", "en") as Outcome.Fail).error.code)
    }

    @Test
    fun verifySendsTheCodeClientAndDevice() = runTest {
        server.enqueue(
            json(200, """{"signed_in":true,"shop_id":5,"member_id":6,"role":"owner","new":true,"link_whatsapp":true,"session":"sess"}"""),
        )
        val r = (repo.verify("9800000047", "482913") as Outcome.Ok).value
        assertEquals(5L, r.shopId)
        assertEquals("sess", r.session)
        assertTrue(r.linkWhatsApp)
        val req = server.takeRequest()
        assertEquals("/api/auth/otp/verify", req.path)
        assertEquals("""{"phone":"9800000047","code":"482913","client":"app","device":"Pixel 7"}""", req.body.readUtf8())
    }

    @Test
    fun verifyErrorsFromTheContract() = runTest {
        server.enqueue(json(400, """{"error":"wrong_code","message":"wrong","tries_left":4}"""))
        server.enqueue(json(400, """{"error":"bad_code","message":"six digits"}"""))
        server.enqueue(json(429, """{"error":"too_many_tries","message":"get a new one"}"""))
        server.enqueue(json(410, """{"error":"code_expired","message":"expired"}"""))
        val wrong = (repo.verify("9800000047", "000000") as Outcome.Fail).error
        assertEquals(ApiError.WRONG_CODE to 4, wrong.code to wrong.triesLeft)
        assertEquals(ApiError.BAD_CODE, (repo.verify("9800000047", "12") as Outcome.Fail).error.code)
        assertEquals(ApiError.TOO_MANY_TRIES, (repo.verify("9800000047", "000000") as Outcome.Fail).error.code)
        assertEquals(ApiError.CODE_EXPIRED, (repo.verify("9800000047", "000000") as Outcome.Fail).error.code)
    }

    @Test
    fun networkFailureIsANetworkError() = runTest {
        server.shutdown()
        assertTrue((repo.start("9800000047", "en") as Outcome.Fail).error.isNetwork)
    }

    @Test
    fun a401FromSigningInIsNotALogoutButFromAnAccountCallItIs() = runTest {
        token = "sess"
        server.enqueue(json(401, """{"error":"login"}"""))
        repo.verify("9800000047", "482913")
        assertEquals("Bearer sess", server.takeRequest().getHeader("Authorization"))
        assertEquals("a 401 from signing in is not a logout", 0, loggedOut)

        server.enqueue(json(401, """{"error":"login"}"""))
        val client = baseClient(AuthInterceptor({ token }, { loggedOut++ }))
        val r = com.kayadukaan.app.data.api.apiCall { kayaApi(server.url("/").toString(), client).linkCode() }
        assertEquals(ApiError.LOGIN, (r as Outcome.Fail).error.code)
        assertEquals("a 401 on the link code is a logout", 1, loggedOut)
    }
}
