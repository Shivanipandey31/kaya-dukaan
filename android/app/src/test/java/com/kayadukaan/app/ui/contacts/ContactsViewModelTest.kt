package com.kayadukaan.app.ui.contacts

import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import com.kayadukaan.app.data.contacts.NumberFill
import com.kayadukaan.app.data.contacts.PhoneContact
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
import org.junit.Before
import org.junit.Test
import java.util.concurrent.CopyOnWriteArrayList
import java.util.concurrent.Executors

@OptIn(ExperimentalCoroutinesApi::class)
class ContactsViewModelTest {
    private val server = MockWebServer()
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val puts = CopyOnWriteArrayList<String>()
    private var reads = 0

    @Before
    fun setUp() {
        Dispatchers.setMain(main)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val json = MockResponse().setHeader("Content-Type", "application/json")
                return when {
                    request.path == "/api/shops/12/customers/no-phone" ->
                        json.setBody("""{"customers":[{"id":7,"name":"Ramesh","aliases":[]},{"id":8,"name":"Suresh","aliases":[]}]}""")
                    request.method == "PUT" -> {
                        val body = request.body.readUtf8()
                        puts += "${request.path} $body"
                        if (body.contains("9800000011")) {
                            json.setResponseCode(409).setBody("""{"error":"phone_saved","message":"x","name":"Ramesh Yadav"}""")
                        } else {
                            json.setBody("""{"id":7,"phone":"…0000"}""")
                        }
                    }
                    else -> MockResponse().setResponseCode(404)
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
        while (!what()) delay(20)
    }

    private val book = listOf(
        PhoneContact("Ramesh Milk", "9800000010"),
        PhoneContact("Ramesh Sharma", "9800000011"),
        PhoneContact("Ramesh Gupta", "9800000013"),
        PhoneContact("Suresh Kumar", "9800000012"),
    )

    private suspend fun vm(): ContactsViewModel {
        val store = FakeSessionStore()
        store.save(Session("t", 12, 34, "owner", "Pixel 7", 0L, mock = true))
        val client = baseClient(AuthInterceptor({ "t" }, {}))
        val url = server.url("/").toString()
        val shop = ShopRepository { kayaApi(url, client) }
        return ContactsViewModel(NumberFill(shop, { reads++; book }, { true }), MockSessionRepository(store, device = "Pixel 7"))
    }

    @Test
    fun deniedMatchesNothingAndAllowedMatchesEveryKhataOnce() = runBlocking {
        val vm = vm()
        vm.allowed(false)
        delay(100)
        assertEquals(0, reads)
        assertEquals(emptyList<String>(), puts.toList())
        vm.allowed(true)
        until { !vm.ui.value.working && vm.ui.value.choices.isNotEmpty() }
        assertEquals(1, vm.ui.value.filled)
        assertEquals(listOf("/api/shops/12/customers/8/phone {\"phone\":\"9800000012\"}"), puts.toList())
        assertEquals(listOf("Ramesh Gupta", "Ramesh Milk", "Ramesh Sharma"), vm.ui.value.choices.single().contacts.map { it.name })
        vm.allowed(true)
        delay(100)
        assertEquals(1, reads)
    }

    @Test
    fun aChoiceIsSentOnlyWhenTappedAndATakenNumberSaysWhose() = runBlocking {
        val vm = vm()
        vm.allowed(true)
        until { vm.ui.value.choices.isNotEmpty() }
        val choice = vm.ui.value.choices.single()
        vm.choose(choice, choice.contacts.first { it.name == "Ramesh Sharma" })
        until { vm.ui.value.taken.isNotEmpty() }
        assertEquals(mapOf(7L to "Ramesh Yadav"), vm.ui.value.taken)
        assertEquals(1, vm.ui.value.choices.size)
        vm.choose(choice, choice.contacts.first { it.name == "Ramesh Milk" })
        until { vm.ui.value.choices.isEmpty() }
        assertEquals(2, vm.ui.value.filled)
        assertEquals("/api/shops/12/customers/7/phone {\"phone\":\"9800000010\"}", puts.last())
    }

    @Test
    fun noneOfTheseSendsNothing() = runBlocking {
        val vm = vm()
        vm.allowed(true)
        until { vm.ui.value.choices.isNotEmpty() }
        val before = puts.size
        vm.none(vm.ui.value.choices.single())
        assertEquals(emptyList<Any>(), vm.ui.value.choices)
        delay(100)
        assertEquals(before, puts.size)
    }
}
