package com.kayadukaan.app.ui.home

import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.EventsClient
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import com.kayadukaan.app.data.contacts.PhoneContact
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
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test
import java.util.Collections
import java.util.concurrent.Executors

/** What the khata does when Kaya could not message someone: one contact, several, or none. */
@OptIn(ExperimentalCoroutinesApi::class)
class HomeNeedPhoneTest {
    private val server = MockWebServer()
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val proposals: MutableList<String> = Collections.synchronizedList(mutableListOf())
    private var needing = """[{"kind":"customer","id":7,"name":"Ramesh"}]"""

    @Before
    fun setUp() {
        Dispatchers.setMain(main)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val json = MockResponse().setHeader("Content-Type", "application/json")
                val path = request.path.orEmpty()
                return when {
                    path == "/api/shops/12/state" -> json.setBody("""{"shop":{"id":12},"customers":[{"id":7,"name":"Ramesh","aliases":["ramesh bhaiya"]}]}""")
                    path == "/api/shops/12/say" -> json.setBody("""{"reply":{"text":"Ramesh ka number khata mein nahi hai.","need_phone":$needing}}""")
                    path.endsWith("/phone/propose") -> {
                        proposals += "$path ${request.body.readUtf8()}"
                        json.setBody("""{"reply":{"text":"Isi number par bhejun?","options":["Haan","Nahi"]}}""")
                    }
                    else -> json.setBody("{}")
                }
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

    private suspend fun model(book: List<PhoneContact>): HomeViewModel {
        val store = FakeSessionStore()
        store.save(Session("t", 12, 34, "owner", "Pixel 7", 0L, mock = true))
        val client = baseClient(AuthInterceptor({ "t" }, {}))
        val url = server.url("/").toString()
        val vm = HomeViewModel(
            ShopRepository { kayaApi(url, client) },
            MockSessionRepository(store, device = "Pixel 7"),
            EventsClient(client, baseUrl = { url }),
            { book },
        )
        until { vm.ui.value.data != null }
        vm.send("Ramesh ko yaad dilao")
        until { vm.ui.value.needPhone.isNotEmpty() && !vm.ui.value.busy }
        return vm
    }

    @Test
    fun oneContactIsProposedWithoutAList() = runBlocking {
        val vm = model(listOf(PhoneContact("Ramesh Kumar", "9800000001"), PhoneContact("Suresh", "9800000004")))
        vm.findNumber(allowed = true)
        until { proposals.isNotEmpty() && !vm.ui.value.busy }
        assertNull(vm.ui.value.choice)
        assertEquals(
            listOf("""/api/shops/12/customers/7/phone/propose {"phone":"9800000001","contact":"Ramesh Kumar","lang":"en"}"""),
            proposals.toList(),
        )
        assertEquals(listOf("Haan", "Nahi"), vm.ui.value.reply?.options)
    }

    @Test
    fun severalContactsAreAllOfferedAndNothingIsSentUntilOneIsTapped() = runBlocking {
        val book = listOf(PhoneContact("Ramesh Kumar", "9800000001"), PhoneContact("Ramesh Gupta", "9800000002"))
        val vm = model(book)
        vm.findNumber(allowed = true)
        until { vm.ui.value.choice != null }
        assertEquals(listOf("Ramesh Gupta", "Ramesh Kumar"), vm.ui.value.choice!!.contacts.map { it.name })
        Thread.sleep(200)
        assertEquals(emptyList<String>(), proposals.toList())

        vm.choose(vm.ui.value.choice!!.need, book[1])
        until { proposals.isNotEmpty() && !vm.ui.value.busy }
        assertEquals(1, proposals.size)
        assertEquals(true, proposals.single().contains("\"phone\":\"9800000002\""))
    }

    @Test
    fun noMatchOrNoPermissionOffersSearchAndTyping() = runBlocking {
        val vm = model(listOf(PhoneContact("Suresh", "9800000004")))
        vm.findNumber(allowed = true)
        until { vm.ui.value.choice != null }
        assertEquals(true, vm.ui.value.choice!!.read && vm.ui.value.choice!!.contacts.isEmpty())
        assertEquals(listOf("Suresh"), vm.searchContacts("sur").map { it.name })
        vm.chooseTyped(vm.ui.value.choice!!.need, "98000 00009")
        until { proposals.isNotEmpty() && !vm.ui.value.busy }
        assertEquals(true, proposals.single().contains(""""phone":"9800000009","contact":"""""))
    }

    @Test
    fun withoutContactsNothingIsReadAndANumberCanStillBeTyped() = runBlocking {
        var reads = 0
        val store = FakeSessionStore()
        store.save(Session("t", 12, 34, "owner", "Pixel 7", 0L, mock = true))
        val client = baseClient(AuthInterceptor({ "t" }, {}))
        val url = server.url("/").toString()
        val vm = HomeViewModel(ShopRepository { kayaApi(url, client) }, MockSessionRepository(store, device = "Pixel 7"), EventsClient(client, baseUrl = { url }), {
            reads++
            emptyList()
        })
        until { vm.ui.value.data != null }
        vm.send("Ramesh ko yaad dilao")
        until { vm.ui.value.needPhone.isNotEmpty() && !vm.ui.value.busy }
        vm.findNumber(allowed = false)
        until { vm.ui.value.choice != null }
        assertEquals(false, vm.ui.value.choice!!.read)
        assertEquals(0, reads)
    }

    @Test
    fun severalPeopleWithoutANumberAreNotProposedOneByOne() = runBlocking {
        needing = """[{"kind":"customer","id":7,"name":"Ramesh"},{"kind":"customer","id":8,"name":"Suresh"}]"""
        val vm = model(listOf(PhoneContact("Ramesh Kumar", "9800000001")))
        vm.findNumber(allowed = true)
        Thread.sleep(200)
        assertEquals(2, vm.ui.value.needPhone.size)
        assertEquals(emptyList<String>(), proposals.toList())
        vm.dismissNeedPhone()
        assertEquals(0, vm.ui.value.needPhone.size)
    }
}
