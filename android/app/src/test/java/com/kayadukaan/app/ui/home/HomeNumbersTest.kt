package com.kayadukaan.app.ui.home

import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.EventsClient
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import com.kayadukaan.app.data.session.FakeSessionStore
import com.kayadukaan.app.data.session.MockSessionRepository
import com.kayadukaan.app.data.session.Session
import com.kayadukaan.app.data.shop.ShopRepository
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.withTimeout
import okhttp3.mockwebserver.Dispatcher
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.util.concurrent.Executors

/** The nudge to allow contacts counts the khatas with no number, and is the owner's alone. */
@OptIn(ExperimentalCoroutinesApi::class)
class HomeNumbersTest {
    private val server = MockWebServer()
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()

    @Before
    fun setUp() {
        Dispatchers.setMain(main)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/shops/12/state" -> MockResponse().setHeader("Content-Type", "application/json").setBody(
                    """{"shop":{"id":12},"customers":[
                        {"id":1,"name":"Ramesh"},{"id":2,"name":"Suresh","phone":"…0002"},{"id":3,"name":"Pintu","phone":""},{"id":4,"name":"Gopal"}
                    ]}""",
                )
                else -> MockResponse().setResponseCode(404)
            }
        }
        server.start()
    }

    @After
    fun tearDown() {
        server.shutdown()
        Dispatchers.resetMain()
        main.close()
    }

    private suspend fun home(role: String): HomeViewModel {
        val store = FakeSessionStore()
        store.save(Session("t", 12, 34, role, "Pixel 7", 0L, mock = true))
        val client = baseClient(AuthInterceptor({ "t" }, {}))
        val url = server.url("/").toString()
        return HomeViewModel(ShopRepository { kayaApi(url, client) }, MockSessionRepository(store, device = "Pixel 7"), EventsClient(client, baseUrl = { url }))
    }

    @Test
    fun theOwnerIsToldHowManyKhatasHaveNoNumber() = runBlocking {
        val vm = home("owner")
        withTimeout(5_000) { while (vm.ui.value.data == null) delay(20) }
        assertTrue(vm.ui.value.owner)
        assertEquals(3, vm.ui.value.missingNumbers)
    }

    @Test
    fun aHelperIsNotTheOneToAllowContacts() = runBlocking {
        val vm = home("helper")
        withTimeout(5_000) { while (vm.ui.value.data == null) delay(20) }
        assertFalse(vm.ui.value.owner)
    }

    @Test
    fun noKhatasNoNudge() {
        assertEquals(0, HomeUi().missingNumbers)
    }
}
