package com.kayadukaan.app.data.api

import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import kotlinx.coroutines.flow.flow
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.sse.EventSource
import okhttp3.sse.EventSourceListener
import okhttp3.sse.EventSources
import java.util.concurrent.TimeUnit

sealed interface LiveEvent {
    /** The stream (re)connected; anything missed while away needs a reload. */
    data object Hello : LiveEvent
    data class ShopChanged(val shopId: Long) : LiveEvent
    data object Disconnected : LiveEvent
}

/** Server-sent events from /api/events, reconnecting until the collector stops. */
class EventsClient(client: OkHttpClient, private val baseUrl: () -> String) {
    private val client = client.newBuilder().readTimeout(0, TimeUnit.MILLISECONDS).build()

    fun events(retryMs: Long = 2_000): Flow<LiveEvent> = flow {
        while (true) {
            once().collect { emit(it) }
            emit(LiveEvent.Disconnected)
            delay(retryMs)
        }
    }

    private fun once(): Flow<LiveEvent> = callbackFlow {
        val req = Request.Builder()
            .url(normalizeBaseUrl(baseUrl()) + "api/events")
            .header("Accept", "text/event-stream")
            .build()
        val source = EventSources.createFactory(client).newEventSource(req, object : EventSourceListener() {
            override fun onEvent(eventSource: EventSource, id: String?, type: String?, data: String) {
                parseEvent(data)?.let { trySend(it) }
            }

            override fun onClosed(eventSource: EventSource) {
                close()
            }

            override fun onFailure(eventSource: EventSource, t: Throwable?, response: Response?) {
                close()
            }
        })
        awaitClose { source.cancel() }
    }

    companion object {
        fun parseEvent(data: String): LiveEvent? {
            val e = runCatching { KayaJson.decodeFromString(ServerEvent.serializer(), data) }.getOrNull() ?: return null
            return when (e.type) {
                "hello" -> LiveEvent.Hello
                "shop" -> e.shopId?.let { LiveEvent.ShopChanged(it) }
                else -> null
            }
        }
    }
}
