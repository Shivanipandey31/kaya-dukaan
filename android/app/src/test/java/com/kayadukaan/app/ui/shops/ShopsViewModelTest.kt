package com.kayadukaan.app.ui.shops

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.MyShop
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import com.kayadukaan.app.data.session.FakeSessionStore
import com.kayadukaan.app.data.session.HttpSessionRepository
import com.kayadukaan.app.data.session.Session
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.asCoroutineDispatcher
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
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
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.util.Collections
import java.util.concurrent.Executors

@OptIn(ExperimentalCoroutinesApi::class)
class ShopsViewModelTest {
    private val server = MockWebServer()
    private val main = Executors.newSingleThreadExecutor().asCoroutineDispatcher()
    private val store = FakeSessionStore()
    private val requests = Collections.synchronizedList(mutableListOf<String>())
    private val bodies = Collections.synchronizedList(mutableListOf<String>())

    /** What GET /api/auth/shops answers. */
    @Volatile
    private var list = shops(asha)

    /** What POST /api/auth/shops answers. */
    @Volatile
    private var added: MockResponse = json(201, """{"id":30,"name":"Balaji Kirana","role":"owner"}""")

    private lateinit var repo: HttpSessionRepository

    companion object {
        const val asha = """{"id":10,"name":"Asha Stores","role":"owner","whatsapp_active":true,"billing":{"status":"trial"}}"""
        const val mehta = """{"id":20,"name":"Mehta Kirana","role":"helper","billing":{"status":"suspended"}}"""

        fun shops(vararg s: String) = """{"shops":[${s.joinToString(",")}],"owned":1,"max_owned":5}"""
        fun json(code: Int, body: String): MockResponse = MockResponse().setResponseCode(code).setHeader("Content-Type", "application/json").setBody(body)
    }

    @Before
    fun setUp() {
        Dispatchers.setMain(main)
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                requests += "${request.method} ${request.path}"
                if (request.method == "POST") bodies += request.body.readUtf8()
                return when (request.requestUrl?.encodedPath) {
                    "/api/auth/shops" -> if (request.method == "POST") added else json(200, list)
                    "/api/me" -> json(200, """{"shop_id":20,"role":"helper"}""")
                    "/api/auth/sessions" -> json(200, "[]")
                    else -> MockResponse().setResponseCode(404)
                }
            }
        }
        server.start()
        val client = baseClient(AuthInterceptor({ store.session.value?.token }, { }))
        val api = kayaApi(server.url("/").toString(), client)
        repo = HttpSessionRepository({ api }, store, device = "Pixel 7")
    }

    @After
    fun tearDown() {
        server.shutdown()
        Dispatchers.resetMain()
        main.close()
    }

    private fun signedIn(shopId: Long = 10, role: String = "owner", picked: Boolean = false) = runBlocking {
        store.save(Session("t", shopId, 34, role, "Pixel 7", 0L, mock = false, picked = picked))
    }

    private suspend fun until(what: () -> Boolean) = withTimeout(5_000) {
        while (!what()) delay(20)
    }

    /** Collects the view model's events, as the screen does. */
    private fun ShopsViewModel.opened(): MutableList<ShopsEvent.Opened> {
        val out = Collections.synchronizedList(mutableListOf<ShopsEvent.Opened>())
        CoroutineScope(main).launch { events.collect { if (it is ShopsEvent.Opened) out += it } }
        return out
    }

    @Test
    fun aNumberWithOneShopOpensItWithoutAsking() = runBlocking {
        signedIn()
        val vm = ShopsViewModel(repo)
        val opened = vm.opened()
        vm.load(choose = true)
        until { opened.isNotEmpty() }
        assertEquals(10L, opened.single().shop.id)
        assertFalse(vm.ui.value.asking)
        assertTrue(store.session.first()!!.picked)
    }

    @Test
    fun severalShopsAskWhichAndThePickedOneOpensWithItsRole() = runBlocking {
        list = shops(asha, mehta)
        signedIn()
        val vm = ShopsViewModel(repo)
        val opened = vm.opened()
        vm.load(choose = true)
        until { vm.ui.value.asking }
        val ui = vm.ui.value
        assertEquals(listOf(10L, 20L), ui.shops.map { it.id })
        assertTrue(ui.shops[0].owner && ui.shops[0].whatsappActive && !ui.shops[0].switchedOff)
        assertTrue(!ui.shops[1].owner && !ui.shops[1].whatsappActive && ui.shops[1].switchedOff)
        assertTrue(opened.isEmpty())

        vm.pick(ui.shops[1])
        until { opened.isNotEmpty() }
        val s = store.session.first()!!
        assertEquals(20L, s.shopId)
        assertEquals("helper", s.role)
        assertTrue(s.picked)
        assertEquals("t", s.token)
        assertFalse(opened.single().lost)
    }

    @Test
    fun theShopPickedOnThisPhoneOpensAgainWithoutAsking() = runBlocking {
        list = shops(asha, mehta)
        signedIn(shopId = 20, role = "helper", picked = true)
        val vm = ShopsViewModel(repo)
        val opened = vm.opened()
        vm.load(choose = true)
        until { opened.isNotEmpty() }
        assertEquals(20L, opened.single().shop.id)
        assertFalse(vm.ui.value.asking)
    }

    @Test
    fun takenOutOfTheOpenShopThePhoneFallsBackToTheNumbersOthers() = runBlocking {
        list = shops(asha, mehta)
        signedIn(shopId = 99, picked = true)
        val vm = ShopsViewModel(repo)
        vm.load(choose = true)
        until { vm.ui.value.asking }
        assertTrue("the list says why", vm.ui.value.lost)

        list = shops(asha)
        val one = ShopsViewModel(repo)
        val opened = one.opened()
        one.load(choose = true)
        until { opened.isNotEmpty() }
        assertEquals(10L, opened.single().shop.id)
        assertTrue("the only other shop opens, saying why", opened.single().lost)
    }

    @Test
    fun homeSeesTheOpenShopIsGoneWithoutChoosing() = runBlocking {
        list = shops(asha)
        signedIn(shopId = 20, role = "helper", picked = true)
        val vm = ShopsViewModel(repo)
        vm.load()
        until { !vm.ui.value.loading }
        assertTrue(vm.ui.value.lost)
        assertFalse(vm.ui.value.asking)
    }

    @Test
    fun switchingFromTheTopOpensTheOtherShopAndTheSameOneDoesNothing() = runBlocking {
        list = shops(asha, mehta)
        signedIn(picked = true)
        val vm = ShopsViewModel(repo)
        val opened = vm.opened()
        vm.load()
        until { !vm.ui.value.loading }
        assertEquals(10L, vm.ui.value.open?.id)
        vm.pick(vm.ui.value.shops[0])
        vm.pick(vm.ui.value.shops[1])
        until { opened.isNotEmpty() }
        delay(100)
        assertEquals(listOf(20L), opened.map { it.shop.id })
        assertEquals(20L, vm.ui.value.openId)
    }

    @Test
    fun aListThatFailsToLoadCanBeTriedAgain() = runBlocking {
        signedIn()
        server.shutdown()
        val vm = ShopsViewModel(repo)
        vm.load(choose = true)
        until { vm.ui.value.failed }
        assertFalse(vm.ui.value.asking)
    }

    @Test
    fun closingTheAddPopupMakesNothing() = runBlocking {
        signedIn(picked = true)
        val vm = ShopsViewModel(repo)
        vm.startAdding()
        vm.setName("Balaji Kirana")
        assertTrue(vm.ui.value.adding)
        vm.cancelAdding()
        assertFalse(vm.ui.value.adding)
        assertEquals("", vm.ui.value.name)
        vm.startAdding()
        assertEquals("the popup starts empty", "", vm.ui.value.name)
        delay(100)
        assertTrue(requests.none { it.startsWith("POST") })
    }

    @Test
    fun anEmptyOrLongNameIsRefusedBeforeAsking() = runBlocking {
        signedIn(picked = true)
        val vm = ShopsViewModel(repo)
        vm.startAdding()
        vm.setName("   ")
        vm.add()
        assertEquals(AddProblem.Empty, vm.ui.value.problem)
        vm.setName("क".repeat(61))
        assertNull("typing clears the problem", vm.ui.value.problem)
        vm.add()
        assertEquals(AddProblem.Long, vm.ui.value.problem)
        assertTrue(requests.none { it.startsWith("POST") })
    }

    @Test
    fun theServersRefusalsAreSaidInTheShopsWords() = runBlocking {
        signedIn(picked = true)
        val cases = listOf(
            json(409, """{"error":"too_many_shops"}""") to AddProblem.TooMany,
            json(409, """{"error":"name_taken"}""") to AddProblem.Taken,
            json(400, """{"error":"name_bad"}""") to AddProblem.Bad,
            json(429, """{"error":"too_many"}""") to AddProblem.Slow,
            json(500, """{"error":"db"}""") to AddProblem.Server,
        )
        for ((answer, problem) in cases) {
            added = answer
            val vm = ShopsViewModel(repo)
            vm.startAdding()
            vm.setName("Balaji Kirana")
            vm.add()
            until { !vm.ui.value.saving && vm.ui.value.problem != null }
            assertEquals(problem, vm.ui.value.problem)
            assertTrue("the popup stays up", vm.ui.value.adding)
            assertEquals(10L, store.session.first()!!.shopId)
        }
        assertEquals(AddProblem.Network, ShopsViewModel.problemOf(ApiError(0, ApiError.NETWORK)))
    }

    @Test
    fun aNewShopIsMadeWithOnlyItsNameAndOpens() = runBlocking {
        signedIn(picked = true)
        val vm = ShopsViewModel(repo)
        val opened = vm.opened()
        vm.startAdding()
        vm.setName("  Balaji Kirana ")
        vm.add()
        until { opened.isNotEmpty() }
        val e = opened.single()
        assertTrue(e.added)
        assertEquals(30L, e.shop.id)
        assertEquals(listOf("""{"name":"Balaji Kirana"}"""), bodies.toList())
        assertFalse(vm.ui.value.adding)
        val s = store.session.first()!!
        assertEquals(30L, s.shopId)
        assertEquals("owner", s.role)
    }

    @Test
    fun theAccountCallsNameTheShopOpenOnThePhone() = runBlocking {
        signedIn(shopId = 20, role = "helper", picked = true)
        assertTrue(repo.me() is Outcome.Ok)
        assertTrue(repo.devices() is Outcome.Ok)
        assertTrue(requests.contains("GET /api/me?shop=20"))
        assertTrue(requests.contains("GET /api/auth/sessions?shop=20"))
        val r = repo.shops() as Outcome.Ok
        assertEquals(1, r.value.owned)
        assertEquals(5, r.value.maxOwned)
    }

    @Test
    fun theFirstShopRule() {
        val a = MyShop(10, role = "owner")
        val b = MyShop(20, role = "helper")
        val picked = Session("t", 20, 0, "helper", "", 0, mock = false, picked = true)
        assertEquals(b, ShopsViewModel.firstShop(listOf(a, b), picked))
        assertNull(ShopsViewModel.firstShop(listOf(a, b), picked.copy(picked = false)))
        assertNull(ShopsViewModel.firstShop(listOf(a, b), picked.copy(shopId = 99)))
        assertEquals(a, ShopsViewModel.firstShop(listOf(a), picked.copy(shopId = 99)))
        assertNull(ShopsViewModel.firstShop(emptyList(), null))
    }
}
