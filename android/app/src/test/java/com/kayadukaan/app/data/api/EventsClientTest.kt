package com.kayadukaan.app.data.api

import kotlinx.coroutines.flow.take
import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test

class EventsClientTest {
    private val server = MockWebServer()
    private var loggedOut = 0
    private lateinit var events: EventsClient

    @Before
    fun setUp() {
        server.start()
        val client = baseClient(AuthInterceptor({ "real-token" }, { loggedOut++ }))
        events = EventsClient(client, baseUrl = { server.url("/").toString() })
    }

    @After
    fun tearDown() = server.shutdown()

    private fun stream(vararg data: String) = MockResponse()
        .setHeader("Content-Type", "text/event-stream")
        .setBody("retry: 2000\n\n" + data.joinToString("") { "data: $it\n\n" })

    @Test
    fun sendsTheSessionAndReadsEvents() = runBlocking {
        server.enqueue(stream("""{"type":"whatsapp","status":{}}""", """{"type":"hello"}""", """{"type":"shop","shop_id":12}"""))
        val got = withTimeout(5_000) { events.events(retryMs = 10).take(2).toList() }
        assertEquals(listOf(LiveEvent.Hello, LiveEvent.ShopChanged(12)), got)
        val req = server.takeRequest()
        assertEquals("/api/events", req.path)
        assertEquals("Bearer real-token", req.getHeader("Authorization"))
    }

    @Test
    fun reconnectsWhenTheStreamEnds() = runBlocking {
        server.enqueue(stream("""{"type":"hello"}"""))
        server.enqueue(stream("""{"type":"hello"}"""))
        val got = withTimeout(5_000) { events.events(retryMs = 10).take(3).toList() }
        assertEquals(listOf(LiveEvent.Hello, LiveEvent.Disconnected, LiveEvent.Hello), got)
    }

    @Test
    fun stopsWhenTheServerRefusesAndSignsOut() = runBlocking {
        server.enqueue(MockResponse().setResponseCode(401).setHeader("Content-Type", "application/json").setBody("""{"error":"login"}"""))
        val got = withTimeout(5_000) { events.events(retryMs = 10).toList() }
        assertEquals(listOf(LiveEvent.Refused), got)
        assertEquals(1, loggedOut)
        assertEquals(1, server.requestCount)
    }

    @Test
    fun notYourShopAlsoStops() = runBlocking {
        server.enqueue(MockResponse().setResponseCode(403).setBody("""{"error":"not_your_shop"}"""))
        val got = withTimeout(5_000) { events.events(retryMs = 10).toList() }
        assertEquals(listOf(LiveEvent.Refused), got)
        assertEquals(0, loggedOut)
    }
}
