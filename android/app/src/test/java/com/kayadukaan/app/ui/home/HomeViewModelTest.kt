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
import org.junit.Before
import org.junit.Test
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.atomic.AtomicInteger

@OptIn(ExperimentalCoroutinesApi::class)
class HomeViewModelTest {
    private val server = MockWebServer()
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val loads = AtomicInteger()
    private val streams = AtomicInteger()

    @Before
    fun setUp() {
        Dispatchers.setMain(main)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse = when (request.path) {
                "/api/shops/12/state" -> {
                    loads.incrementAndGet()
                    MockResponse().setHeader("Content-Type", "application/json").setBody("""{"shop":{"id":12}}""")
                }
                "/api/events" -> {
                    streams.incrementAndGet()
                    MockResponse()
                        .setHeader("Content-Type", "text/event-stream")
                        .setBody("data: {\"type\":\"hello\"}\n\n" + ":\n".repeat(500))
                        .throttleBody(2, 20, TimeUnit.MILLISECONDS)
                }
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

    private suspend fun until(what: () -> Boolean) = withTimeout(5_000) {
        while (!what()) kotlinx.coroutines.delay(20)
    }

    @Test
    fun reloadsWhenTheScreenComesBack() = runBlocking {
        val store = FakeSessionStore()
        store.save(Session("t", 12, 34, "owner", "Pixel 7", 0L, mock = true))
        val client = baseClient(AuthInterceptor({ "t" }, {}))
        val url = server.url("/").toString()
        val vm = HomeViewModel(
            ShopRepository { kayaApi(url, client) },
            MockSessionRepository(store, device = "Pixel 7"),
            EventsClient(client, baseUrl = { url }),
        )
        until { loads.get() == 1 }

        vm.startLive()
        until { vm.ui.value.live }
        vm.stopLive()
        vm.startLive()
        until { streams.get() == 2 && vm.ui.value.live }

        until { loads.get() == 2 }
        vm.stopLive()
        assertEquals(2, loads.get())
    }
}
