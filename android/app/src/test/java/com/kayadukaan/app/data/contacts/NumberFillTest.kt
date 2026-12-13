package com.kayadukaan.app.data.contacts

import com.kayadukaan.app.data.api.AuthInterceptor
import com.kayadukaan.app.data.api.baseClient
import com.kayadukaan.app.data.api.kayaApi
import com.kayadukaan.app.data.shop.ShopRepository
import kotlinx.coroutines.test.runTest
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
import java.util.concurrent.CopyOnWriteArrayList

/** A fake server that keeps every request, to check that none carries more than one number. */
class NumberFillTest {
    private val server = MockWebServer()
    private val seen = CopyOnWriteArrayList<Pair<String, String>>()
    private var khatas = """[{"id":7,"name":"Ramesh","aliases":["ramesh"]}]"""
    private val takenBy = mutableMapOf<String, String>()
    private var allowed = true
    private var reads = 0
    private lateinit var shop: ShopRepository

    private val book = listOf(
        PhoneContact("Ramesh Milk", "9800000010"),
        PhoneContact("Suresh Sharma", "9800000004"),
        PhoneContact("Pintu Garage", "9800000006"),
        PhoneContact("Plumber", "9800000007"),
    )

    @Before
    fun setUp() {
        server.dispatcher = object : Dispatcher() {
            override fun dispatch(request: RecordedRequest): MockResponse {
                val body = request.body.readUtf8()
                seen += "${request.method} ${request.path}" to body
                val json = MockResponse().setHeader("Content-Type", "application/json")
                return when {
                    request.path == "/api/shops/12/customers/no-phone" -> json.setBody("""{"customers":$khatas}""")
                    request.method == "PUT" -> {
                        val phone = Regex("\"phone\":\"(\\d+)\"").find(body)?.groupValues?.get(1).orEmpty()
                        takenBy[phone]?.let { json.setResponseCode(409).setBody("""{"error":"phone_saved","message":"x","name":"$it"}""") }
                            ?: json.setBody("""{"id":7,"phone":"…${phone.takeLast(4)}"}""")
                    }
                    else -> MockResponse().setResponseCode(404)
                }
            }
        }
        server.start()
        val api = kayaApi(server.url("/").toString(), baseClient(AuthInterceptor({ "t" }, {})))
        shop = ShopRepository { api }
    }

    @After
    fun tearDown() {
        // No request the app makes ever carries more than one number, nor any contact's name.
        for ((what, body) in seen) {
            val numbers = Regex("\\d{10}").findAll(body).count()
            assertTrue("$what sent $numbers numbers: $body", numbers <= 1)
            assertFalse("$what sent a contact's name: $body", body.contains("Milk") || body.contains("Plumber") || body.contains("Suresh"))
        }
        server.shutdown()
    }

    private fun fill(contacts: List<PhoneContact> = book) = NumberFill(shop, { reads++; contacts }, { allowed })

    private fun puts() = seen.filter { it.first.startsWith("PUT") }

    @Test
    fun oneFittingContactIsSavedWithNoPrompt() = runTest {
        assertNull(fill().one(12, 7))
        assertEquals(listOf("PUT /api/shops/12/customers/7/phone" to """{"phone":"9800000010"}"""), puts())
    }

    @Test
    fun twoFittingContactsComeBackToChooseAndNothingIsSent() = runTest {
        val two = book + PhoneContact("Ramesh Sharma", "9800000011")
        val choice = fill(two).one(12, 7)
        assertEquals(listOf("Ramesh Milk", "Ramesh Sharma"), choice?.contacts?.map { it.name })
        assertEquals(emptyList<Pair<String, String>>(), puts())
        assertEquals(Saved.Ok, fill(two).save(12, 7, choice!!.contacts[1].phone))
        assertEquals(listOf("PUT /api/shops/12/customers/7/phone" to """{"phone":"9800000011"}"""), puts())
    }

    @Test
    fun noFittingContactSendsNothing() = runTest {
        khatas = """[{"id":7,"name":"Gopal","aliases":[]}]"""
        assertNull(fill().one(12, 7))
        assertEquals(emptyList<Pair<String, String>>(), puts())
    }

    @Test
    fun aKhataThatHasANumberIsLeftAlone() = runTest {
        assertNull(fill().one(12, 99))
        assertEquals(emptyList<Pair<String, String>>(), puts())
    }

    @Test
    fun withoutPermissionNothingIsReadOrSent() = runTest {
        allowed = false
        assertNull(fill().one(12, 7))
        assertEquals(FillAll(0, emptyList(), failed = false), fill().all(12))
        assertEquals(0, reads)
        assertEquals(emptyList<Pair<String, String>>(), seen.toList())
    }

    @Test
    fun aNumberOnAnotherKhataIsRefusedWithItsName() = runTest {
        takenBy["9800000010"] = "Ramesh Yadav"
        assertEquals(Saved.Taken("Ramesh Yadav"), fill().save(12, 7, "9800000010"))
    }

    @Test
    fun allowingLaterMatchesEveryKhataInOneGo() = runTest {
        khatas = """[
            {"id":7,"name":"Ramesh doodh wala","aliases":[]},
            {"id":8,"name":"Suresh","aliases":["sharma ji"]},
            {"id":9,"name":"Pintu","aliases":[]},
            {"id":10,"name":"Gopal","aliases":[]}
        ]"""
        val book = book + PhoneContact("Pintu Singh", "9800000012")
        val r = fill(book).all(12)
        assertEquals(2, r.filled)
        assertEquals(listOf(9L), r.choices.map { it.customer.id })
        assertEquals(listOf("Pintu Garage", "Pintu Singh"), r.choices.single().contacts.map { it.name })
        assertEquals(
            listOf(
                "PUT /api/shops/12/customers/7/phone" to """{"phone":"9800000010"}""",
                "PUT /api/shops/12/customers/8/phone" to """{"phone":"9800000004"}""",
            ),
            puts(),
        )
        assertEquals(1, reads)
    }

    @Test
    fun theSameNumberIsNotGivenToTwoKhatas() = runTest {
        khatas = """[{"id":7,"name":"Ramesh","aliases":[]},{"id":8,"name":"Ramesh Milk","aliases":[]}]"""
        val r = fill().all(12)
        assertEquals(1, r.filled)
        assertEquals(1, puts().size)
    }
}
