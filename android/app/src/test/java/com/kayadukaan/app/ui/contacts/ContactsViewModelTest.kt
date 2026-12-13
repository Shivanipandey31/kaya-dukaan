package com.kayadukaan.app.ui.contacts

import com.kayadukaan.app.data.api.AuthInterceptor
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

@OptIn(ExperimentalCoroutinesApi::class)
class ContactsViewModelTest {
    private val server = MockWebServer()
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val writes: MutableList<String> = Collections.synchronizedList(mutableListOf())
    private val book = listOf(
        PhoneContact("Ramesh Kumar", "9800000001"),
        PhoneContact("Ramesh Gupta", "9800000002"),
        PhoneContact("Suresh", "9800000004"),
    )

    @Before
    fun setUp() {
        Dispatchers.setMain(main)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val json = MockResponse().setHeader("Content-Type", "application/json")
                if (request.path == "/api/shops/12/state") {
                    return json.setBody(
                        """{"shop":{"id":12},"customers":[
                           {"id":1,"name":"Ramesh","aliases":["ramesh bhaiya"],"balance":500},
                           {"id":2,"name":"Ramesh Bhaiya","aliases":[],"balance":100},
                           {"id":3,"name":"Suresh","aliases":[],"phone":"…0004","balance":0}]}""",
                    )
                }
                val body = request.body.readUtf8()
                writes += "${request.method} ${request.path} $body"
                return when {
                    body.contains("9800000004") && !body.contains("\"shared\":true") ->
                        json.setResponseCode(409).setBody("""{"error":"phone_saved","message":"x","name":"Suresh"}""")
                    request.method == "DELETE" -> json.setBody("""{"id":3,"phone":""}""")
                    else -> json.setBody("""{"id":1,"phone":"…${body.substringAfter("\"phone\":\"").take(10).takeLast(4)}"}""")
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

    private suspend fun model(): ContactsViewModel {
        val store = FakeSessionStore()
        store.save(Session("t", 12, 34, "owner", "Pixel 7", 0L, mock = true))
        val url = server.url("/").toString()
        val client = baseClient(AuthInterceptor({ "t" }, {}))
        val vm = ContactsViewModel(ShopRepository { kayaApi(url, client) }, MockSessionRepository(store, device = "Pixel 7")) { book }
        until { !vm.ui.value.loading }
        vm.readContacts()
        until { vm.ui.value.contacts != null }
        return vm
    }

    @Test
    fun similarNamesAreAllChoicesAndNothingIsSavedWithoutATap() = runBlocking {
        val vm = model()
        val ramesh = vm.ui.value.customers.first { it.id == 1L }
        assertEquals(listOf("Ramesh Gupta", "Ramesh Kumar"), vm.suggestions(ramesh).map { it.name })
        assertNull(vm.ui.value.ask)
        assertEquals(emptyList<String>(), writes.toList())

        vm.choose(ramesh, book[1])
        val ask = vm.ui.value.ask as Ask.Save
        assertEquals("9800000002" to "Ramesh Gupta", ask.phone to ask.contact)
        Thread.sleep(200)
        assertEquals(emptyList<String>(), writes.toList())

        vm.confirm()
        until { vm.ui.value.ask == null && !vm.ui.value.saving }
        assertEquals(listOf("""PUT /api/shops/12/customers/1/phone {"phone":"9800000002","shared":false}"""), writes.toList())
        assertEquals("…0002", vm.ui.value.customers.first { it.id == 1L }.phone)
    }

    @Test
    fun oneContactForTwoCustomersIsConfirmedForEachSeparately() = runBlocking {
        val vm = model()
        val (first, second) = vm.ui.value.customers.filter { it.id == 1L || it.id == 2L }
        assertEquals(vm.suggestions(first).map { it.phone }.toSet(), vm.suggestions(second).map { it.phone }.toSet())

        vm.choose(first, book[0])
        vm.confirm()
        until { vm.ui.value.ask == null && !vm.ui.value.saving }
        assertEquals(1, writes.size)
        assertEquals("", vm.ui.value.customers.first { it.id == 2L }.phone)
    }

    @Test
    fun aNumberAnotherCustomerHasAsksAgainAndCancelSendsNothingMore() = runBlocking {
        val vm = model()
        val ramesh = vm.ui.value.customers.first { it.id == 1L }
        vm.choose(ramesh, book[2])
        vm.confirm()
        until { (vm.ui.value.ask as? Ask.Save)?.sharedWith != null && !vm.ui.value.saving }
        assertEquals("Suresh", (vm.ui.value.ask as Ask.Save).sharedWith)
        vm.dismiss()
        Thread.sleep(200)
        assertEquals(1, writes.size)

        vm.choose(ramesh, book[2])
        vm.confirm()
        until { (vm.ui.value.ask as? Ask.Save)?.sharedWith != null && !vm.ui.value.saving }
        vm.confirm()
        until { vm.ui.value.ask == null && !vm.ui.value.saving }
        assertEquals("""PUT /api/shops/12/customers/1/phone {"phone":"9800000004","shared":true}""", writes.last())
    }

    @Test
    fun aTypedNumberIsCheckedOnThePhoneAndRemovingAsksFirst() = runBlocking {
        val vm = model()
        val ramesh = vm.ui.value.customers.first { it.id == 1L }
        vm.chooseTyped(ramesh, "12345")
        assertNull(vm.ui.value.ask)
        vm.chooseTyped(ramesh, "+91 98000 00009")
        assertEquals("9800000009", (vm.ui.value.ask as Ask.Save).phone)
        vm.dismiss()

        val suresh = vm.ui.value.customers.first { it.id == 3L }
        vm.askRemove(suresh)
        assertEquals(emptyList<String>(), writes.toList())
        vm.confirm()
        until { vm.ui.value.ask == null && !vm.ui.value.saving }
        assertEquals("DELETE /api/shops/12/customers/3/phone ", writes.single())
        assertEquals("", vm.ui.value.customers.first { it.id == 3L }.phone)
    }
}
