package com.kayadukaan.app.data.shop

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.NoPhoneCustomer
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import kotlinx.coroutines.test.runTest
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test

class ShopRepositoryPhoneTest {
    private val server = MockWebServer()
    private lateinit var repo: ShopRepository

    @Before
    fun setUp() {
        server.start()
        val api = kayaApi(server.url("/").toString(), baseClient(AuthInterceptor({ "t" }, {})))
        repo = ShopRepository { api }
    }

    @After
    fun tearDown() = server.shutdown()

    private fun json(code: Int, body: String) = MockResponse().setResponseCode(code).setHeader("Content-Type", "application/json").setBody(body)

    @Test
    fun savingSendsOneNumberForOneKhata() = runTest {
        server.enqueue(json(200, """{"id":7,"phone":"…0002"}"""))
        assertEquals(Outcome.Ok("…0002"), repo.setCustomerPhone(12, 7, "9800000002"))
        val req = server.takeRequest()
        assertEquals("PUT", req.method)
        assertEquals("/api/shops/12/customers/7/phone", req.path)
        assertEquals("""{"phone":"9800000002"}""", req.body.readUtf8())
        assertEquals("Bearer t", req.getHeader("Authorization"))
    }

    @Test
    fun aNumberOnAnotherKhataNamesIt() = runTest {
        server.enqueue(json(409, """{"error":"phone_saved","message":"this number is already saved for Ramesh","name":"Ramesh"}"""))
        server.enqueue(json(409, """{"error":"member_phone","message":"x"}"""))
        val e = (repo.setCustomerPhone(12, 8, "9800000002") as Outcome.Fail).error
        assertEquals(ApiError.PHONE_SAVED, e.code)
        assertEquals("Ramesh", e.name)
        assertEquals(ApiError.MEMBER_PHONE, (repo.setCustomerPhone(12, 7, "9811110001") as Outcome.Fail).error.code)
    }

    @Test
    fun khatasWithoutANumberAreListed() = runTest {
        server.enqueue(json(200, """{"customers":[{"id":7,"name":"Ramesh","aliases":["ramesh bhaiya"]}]}"""))
        assertEquals(Outcome.Ok(listOf(NoPhoneCustomer(7, "Ramesh", listOf("ramesh bhaiya")))), repo.customersWithoutPhone(12))
        val req = server.takeRequest()
        assertEquals("GET", req.method)
        assertEquals("/api/shops/12/customers/no-phone", req.path)
    }
}
