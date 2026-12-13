package com.kayadukaan.app.data.api

import kotlinx.serialization.builtins.ListSerializer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class JsonParsingTest {
    private inline fun <reified T> parse(json: String): T = KayaJson.decodeFromString(json)

    @Test
    fun otpStartResponse() {
        val r = parse<OtpStartResponse>(
            """{"sent":true,"phone":"919800000047","expires_at":"2026-12-12T10:10:00.123456789+05:30","resend_after":60}""",
        )
        assertTrue(r.sent)
        assertEquals("919800000047", r.phone)
        assertEquals(60L, r.resendAfter)
        assertEquals("2026-12-12T10:10:00.123456789+05:30", r.expiresAt)
    }

    @Test
    fun startErrors() {
        val bad = ApiError.from(400, """{"error":"bad_phone","message":"phone must be an Indian mobile number, like 9812345678"}""")
        assertEquals(ApiError.BAD_PHONE, bad.code)
        assertEquals(400, bad.status)
        assertEquals(ApiError.TOO_MANY, ApiError.from(429, """{"error":"too_many"}""").code)
        assertEquals(ApiError.WHATSAPP_OFF, ApiError.from(503, """{"error":"whatsapp_off","message":"off"}""").code)
        assertEquals("http_502", ApiError.from(502, "<html>bad gateway</html>").code)
        assertEquals("http_500", ApiError.from(500, null).code)
        assertTrue(ApiError.from(401, """{"error":"login"}""").isLoggedOut)
        assertEquals(ApiError.NOT_YOUR_SHOP, ApiError.from(403, """{"error":"not_your_shop"}""").code)
    }

    @Test
    fun otpErrorsCarryTriesLeftAndRetryAfter() {
        val wrong = ApiError.from(400, """{"error":"wrong_code","message":"wrong","tries_left":3}""")
        assertEquals(ApiError.WRONG_CODE, wrong.code)
        assertEquals(3, wrong.triesLeft)
        val wait = ApiError.from(429, """{"error":"wait","message":"later","retry_after":42}""")
        assertEquals(ApiError.WAIT, wait.code)
        assertEquals(42L, wait.retryAfter)
        assertNull(ApiError.from(410, """{"error":"code_expired"}""").triesLeft)
    }

    @Test
    fun signedInForTheApp() {
        val s = parse<SignedIn>(
            """{"signed_in":true,"shop_id":12,"member_id":34,"role":"owner","new":true,"link_whatsapp":true,"session":"opaque.session"}""",
        )
        assertTrue(s.signedIn)
        assertEquals(12L, s.shopId)
        assertEquals(34L, s.memberId)
        assertTrue(s.new)
        assertTrue(s.linkWhatsApp)
        assertEquals("opaque.session", s.session)
    }

    @Test
    fun signedInWithoutTheNewFieldsIsAKnownShop() {
        val s = parse<SignedIn>("""{"signed_in":true,"shop_id":12,"member_id":34,"role":"helper"}""")
        assertFalse(s.new)
        assertFalse(s.linkWhatsApp)
        assertNull(s.session)
    }

    @Test
    fun verifyRequestCarriesClientAndDevice() {
        val json = KayaJson.encodeToString(OtpVerifyRequest.serializer(), OtpVerifyRequest("9800000047", "482913", device = "Pixel 7"))
        assertEquals("""{"phone":"9800000047","code":"482913","client":"app","device":"Pixel 7"}""", json)
    }

    @Test
    fun linkCode() {
        val c = parse<LinkCode>(
            """{"code":"KAYA-7Q4M2X","message":"Hi Kaya 🙏 My link code: KAYA-7Q4M2X","wa_link":"https://wa.me/919800000001?text=Hi","kaya_number":"919800000001",
               "expires_at":"2026-12-12T10:25:00Z","wa_qr":"data:image/png;base64,AAAA"}""",
        )
        assertEquals("KAYA-7Q4M2X", c.code)
        assertEquals("https://wa.me/919800000001?text=Hi", c.waLink)
    }

    @Test
    fun meWithWhatsApp() {
        val m = parse<Me>("""{"shop_id":12,"role":"owner","whatsapp_chatted":true,"whatsapp_linked":"0061"}""")
        assertTrue(m.whatsappChatted)
        assertEquals("0061", m.whatsappLinked)
        assertEquals("", parse<Me>("""{"shop_id":12}""").whatsappLinked)
    }

    @Test
    fun me() {
        val m = parse<Me>(
            """{"shop_id":12,"member_id":34,"role":"owner","shop_name":"Sharma Kirana","owner_name":"Ramesh","lang":"hi","onboarded":true}""",
        )
        assertEquals(Me(12, 34, "owner", "Sharma Kirana", "Ramesh", "hi", true), m)
    }

    @Test
    fun sessionsList() {
        val list = KayaJson.decodeFromString(
            ListSerializer(DeviceSession.serializer()),
            """[{"id":"s1","client":"app","device":"Pixel 7","created_at":"2026-12-01T10:00:00Z","last_seen":"2026-12-12T09:00:00Z","current":true},
                {"id":42,"client":"web","device":"Chrome on Mac","created_at":"2026-12-02T10:00:00Z","last_seen":"2026-12-11T09:00:00Z","current":false}]""",
        )
        assertEquals(2, list.size)
        assertTrue(list[0].current)
        assertEquals("42", list[1].id)
        assertEquals("web", list[1].client)
    }

    @Test
    fun meWithSessionId() {
        val m = parse<Me>(
            """{"shop_id":12,"member_id":34,"role":"helper","session_id":901,"shop_name":"Sharma Kirana","owner_name":"Ramesh","lang":"kn","onboarded":false}""",
        )
        assertEquals(901L, m.sessionId)
        assertEquals("helper", m.role)
        assertEquals("kn", m.lang)
    }

    @Test
    fun sessionsListAsTheServerWritesIt() {
        val list = KayaJson.decodeFromString(
            ListSerializer(DeviceSession.serializer()),
            """[{"id":901,"shop_id":12,"member_id":34,"role":"owner","client":"app","device":"Google Pixel 7",
                 "created_at":"2026-12-01T10:00:00.123456+05:30","last_seen":"2026-12-12T09:00:00+05:30","expires_at":"2027-02-10T09:00:00+05:30","current":true},
                {"id":902,"shop_id":12,"member_id":35,"role":"helper","client":"web","device":"",
                 "created_at":"2026-12-02T10:00:00Z","last_seen":"2026-12-11T09:00:00Z","expires_at":"2027-02-09T09:00:00Z","current":false}]""",
        )
        assertEquals(listOf("901", "902"), list.map { it.id })
        assertTrue(list[0].current)
        assertEquals("Google Pixel 7", list[0].device)
        assertEquals("", list[1].device)
        assertEquals(listOf("owner", "helper"), list.map { it.role })
    }

    @Test
    fun shopStateFromTheServer() {
        val s = parse<ShopState>(STATE)
        assertEquals("Sharma Kirana", s.shop.name)
        assertTrue(s.shop.onboarded)
        assertEquals(1, s.customers.size)
        assertEquals(listOf("Ramesh bhaiya"), s.customers[0].aliases)
        assertTrue(s.customers[0].overdue)
        assertEquals(260L, s.customers[0].balance)
        assertEquals(2, s.entries.size)
        assertTrue(s.entries[0].isCredit)
        assertEquals(9L, s.entries[0].audioId)
        assertEquals("helper", s.entries[0].writtenBy?.role)
        assertEquals("2026-12-12T09:30:00Z", s.entries[1].undoneAt)
        assertEquals(2, s.messages.size)
        assertTrue(s.messages[1].fromKaya)
        assertEquals(260L, s.today.creditGiven)
        assertEquals(1, s.today.customersOwing)
        assertEquals(1, s.today.overdue.size)
    }

    @Test
    fun emptyShopStateHasNullLists() {
        val s = parse<ShopState>(
            """{"shop":{"id":5,"name":"","phone":"web-x","lang":"hi","onboarded":false,"paused":false,"is_demo":false,"owner_name":"",
               "billing":{"status":"trial","plan":"","days_left":14,"admin_paused":false}},
               "customers":null,"entries":null,"products":null,"orders":null,"reminders":null,"actions":null,"messages":null,"members":null,
               "today":{"credit_given":0,"credit_count":0,"payments_received":0,"payment_count":0,"outstanding":0,"customers_owing":0,"overdue":null}}""",
        )
        assertTrue(s.customers.isEmpty())
        assertTrue(s.entries.isEmpty())
        assertTrue(s.messages.isEmpty())
        assertTrue(s.today.overdue.isEmpty())
        assertFalse(s.shop.onboarded)
    }

    @Test
    fun sayReply() {
        val r = parse<SayResponse>(
            """{"transcript":"Ramesh 200 udhaar","engine":"browser","reply":{"text":"Ramesh ke khate mein 200 likh diya.","speak":"Ramesh ke khate mein do sau likh diya",
               "lang":"hi","card":{"type":"entry","data":{"entry_id":77,"customer":"Ramesh","call":"Ramesh bhaiya","kind":"credit","amount":200,"balance":460,"items":"","said":"Ramesh 200 udhaar"}},
               "options":["Galat hai, hata do"],"intent":{"kind":"credit"},"saved":true}}""",
        )
        assertEquals("Ramesh 200 udhaar", r.transcript)
        val reply = r.reply!!
        assertTrue(reply.saved)
        assertEquals("entry", reply.card?.type)
        assertEquals(listOf("Galat hai, hata do"), reply.options)
    }

    @Test
    fun voiceReply() {
        val r = parse<SayResponse>(
            """{"transcript":"रमेश 200 उधार","stt_confidence":0.91,"lang":"hi","engine":"groq-whisper","reply":{"text":"ok","speak":"ok","lang":"hi","saved":false}}""",
        )
        assertEquals("groq-whisper", r.engine)
        assertNull(r.reply?.card)
    }

    @Test
    fun suspendedShopReplyCanBeNull() {
        assertNull(parse<SayResponse>("""{"reply":null}""").reply)
    }

    @Test
    fun config() {
        val c = parse<ServerConfig>(
            """{"stt":"browser","nlu":"built-in","tts":"browser","keys":{"groq":false,"elevenlabs":false},
               "whatsapp":{"enabled":false,"wanted":false},"undo_mins":10}""",
        )
        assertFalse(c.keys.groq)
        assertTrue(parse<ServerConfig>("""{"keys":{"groq":true}}""").keys.groq)
    }

    @Test
    fun events() {
        assertEquals(LiveEvent.Hello, EventsClient.parseEvent("""{"type":"hello"}"""))
        assertEquals(LiveEvent.ShopChanged(12), EventsClient.parseEvent("""{"type":"shop","shop_id":12}"""))
        assertNull(EventsClient.parseEvent("""{"type":"whatsapp","status":{"state":"connected"}}"""))
        assertNull(EventsClient.parseEvent("""{"type":"shop"}"""))
        assertNull(EventsClient.parseEvent("not json"))
    }

    companion object {
        val STATE = """
            {"shop":{"id":12,"name":"Sharma Kirana","phone":"919812345678","lang":"hi","onboarded":true,"paused":false,"is_demo":false,"owner_name":"Ramesh",
              "billing":{"status":"trial","plan":"","paid_until":"2026-12-20T00:00:00Z","days_left":8,"admin_paused":false}},
             "customers":[{"id":1,"name":"Ramesh","aliases":["Ramesh bhaiya"],"phone":"919800000002","balance":260,
               "last_payment":null,"last_entry":"2026-12-12T09:00:00+05:30","first_entry":"2026-11-01T09:00:00+05:30","overdue":true}],
             "entries":[
               {"id":10,"customer_id":1,"customer_name":"Ramesh","kind":"credit","amount":260,"items":"aata","transcript":"Ramesh ne 260 liya",
                "audio_id":9,"source":"whatsapp","created_at":"2026-12-12T09:00:00+05:30","written_by":{"member_id":3,"role":"helper","name":"Beta"}},
               {"id":9,"customer_id":1,"customer_name":"Ramesh","kind":"payment","amount":100,"items":"","transcript":"",
                "source":"web","created_at":"2026-12-11T09:00:00Z","undone_at":"2026-12-12T09:30:00Z"}],
             "products":[{"id":1,"name":"Aata","aliases":[],"unit":"kg","stock":4,"reorder_level":5,"reorder_qty":20,"distributor_name":"Gupta Traders"}],
             "orders":[],"reminders":[],"actions":[],
             "messages":[
               {"id":1,"role":"owner","text":"Ramesh ne 260 liya","speak":"","lang":"hi","source":"whatsapp","meta":null,"created_at":"2026-12-12T09:00:00+05:30"},
               {"id":2,"role":"kaya","text":"Likh diya","speak":"Likh diya","lang":"hi","source":"whatsapp",
                "meta":{"card":{"type":"entry","data":{"entry_id":10,"customer":"Ramesh","kind":"credit","amount":260,"balance":260}},"options":["Galat hai, hata do"]},
                "created_at":"2026-12-12T09:00:01+05:30"}],
             "members":[{"id":3,"role":"helper"}],
             "today":{"credit_given":260,"credit_count":1,"payments_received":0,"payment_count":0,"outstanding":260,"customers_owing":1,
               "overdue":[{"id":1,"name":"Ramesh","aliases":[],"balance":260,"overdue":true}]}}
        """.trimIndent()
    }
}
