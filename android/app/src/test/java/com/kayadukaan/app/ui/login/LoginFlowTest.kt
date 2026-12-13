package com.kayadukaan.app.ui.login

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.StatusResponse
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class LoginFlowTest {
    private val auth = FakeAuth()

    private fun TestScope.flow() = LoginFlow(
        scope = backgroundScope,
        auth = auth,
        lang = { "hi" },
        now = { testScheduler.currentTime },
    )

    private fun TestScope.waiting(f: LoginFlow): LoginState.Waiting {
        f.onPhoneChange("+91 98123 45678")
        f.submit()
        runCurrent()
        return f.state.value as LoginState.Waiting
    }

    @Test
    fun badPhoneStaysOnThePhoneStepWithoutCallingTheServer() = runTest {
        val f = flow()
        f.onPhoneChange("12345")
        f.submit()
        runCurrent()
        assertEquals(LoginError.BadPhone, (f.state.value as LoginState.EnterPhone).error)
        assertTrue(auth.starts.isEmpty())
    }

    @Test
    fun typingClearsTheError() = runTest {
        val f = flow()
        f.onPhoneChange("12345")
        f.submit()
        f.onPhoneChange("98")
        assertNull((f.state.value as LoginState.EnterPhone).error)
    }

    @Test
    fun startSendsTheNormalizedPhoneAndLanguageAndOpensWhatsApp() = runTest {
        val f = flow()
        val w = waiting(f)
        assertEquals(listOf("9812345678" to "hi"), auth.starts)
        assertEquals("9812345678", w.phone)
        assertEquals(600L, w.secondsLeft)
        assertEquals(LoginEffect.OpenWhatsApp(w.start.waLink), f.effects.first())
    }

    @Test
    fun countdownUsesExpiresAtWhenItIsSensible() = runTest {
        auth.startResults.addLast(
            Outcome.Ok(FakeAuth.started(1).copy(expiresAt = java.time.Instant.ofEpochMilli(5 * 60_000).toString())),
        )
        val w = waiting(flow())
        assertEquals(300L, w.secondsLeft)
    }

    @Test
    fun pollsEveryTwoSecondsAndCountsDown() = runTest {
        val f = flow()
        waiting(f)
        advanceTimeBy(2_001)
        assertEquals(1, auth.polls.size)
        advanceTimeBy(2_000)
        assertEquals(2, auth.polls.size)
        assertEquals(596L, (f.state.value as LoginState.Waiting).secondsLeft)
    }

    @Test
    fun waitingThenVerified() = runTest {
        val f = flow()
        waiting(f)
        advanceTimeBy(2_001)
        assertTrue(f.state.value is LoginState.Waiting)
        val verified = StatusResponse(StatusResponse.VERIFIED, shopId = 7, memberId = 3, role = "owner", new = true)
        auth.status = Outcome.Ok(verified)
        advanceTimeBy(2_000)
        assertEquals(LoginState.Verified("9812345678", verified), f.state.value)
        val polls = auth.polls.size
        advanceTimeBy(10_000)
        assertEquals("stops polling once verified", polls, auth.polls.size)
    }

    @Test
    fun serverSaysExpired() = runTest {
        val f = flow()
        waiting(f)
        auth.status = Outcome.Ok(StatusResponse(StatusResponse.EXPIRED))
        advanceTimeBy(2_001)
        assertEquals(LoginState.Expired("9812345678"), f.state.value)
    }

    @Test
    fun badTokenCountsAsExpired() = runTest {
        val f = flow()
        waiting(f)
        auth.status = Outcome.Fail(ApiError(400, ApiError.BAD_TOKEN))
        advanceTimeBy(2_001)
        assertTrue(f.state.value is LoginState.Expired)
    }

    @Test
    fun countdownRunningOutExpiresWithoutTheServer() = runTest {
        val f = flow()
        waiting(f)
        auth.status = Outcome.Fail(ApiError(0, ApiError.NETWORK))
        advanceTimeBy(600_001)
        assertTrue(f.state.value is LoginState.Expired)
    }

    @Test
    fun networkErrorWhileWaitingKeepsPollingAndRecovers() = runTest {
        val f = flow()
        waiting(f)
        auth.status = Outcome.Fail(ApiError(0, ApiError.NETWORK))
        advanceTimeBy(2_001)
        assertTrue((f.state.value as LoginState.Waiting).offline)
        auth.status = Outcome.Ok(StatusResponse(StatusResponse.WAITING))
        advanceTimeBy(2_000)
        assertFalse((f.state.value as LoginState.Waiting).offline)
    }

    @Test
    fun startErrorsMapToTheirMessages() = runTest {
        val cases = mapOf(
            ApiError(400, ApiError.BAD_PHONE) to LoginError.BadPhone,
            ApiError(429, ApiError.TOO_MANY) to LoginError.TooMany,
            ApiError(503, ApiError.WHATSAPP_OFF) to LoginError.WhatsAppOff,
            ApiError(0, ApiError.NETWORK) to LoginError.Network,
            ApiError(500, "signup") to LoginError.Server,
            ApiError(429, "http_429") to LoginError.TooMany,
        )
        for ((error, expected) in cases) {
            auth.startResults.addLast(Outcome.Fail(error))
            val f = flow()
            f.onPhoneChange("9812345678")
            f.submit()
            runCurrent()
            val s = f.state.value as LoginState.EnterPhone
            assertEquals(expected, s.error)
            assertFalse(s.sending)
        }
    }

    @Test
    fun resendFromExpiredStartsANewWait() = runTest {
        val f = flow()
        waiting(f)
        auth.status = Outcome.Ok(StatusResponse(StatusResponse.EXPIRED))
        advanceTimeBy(2_001)
        auth.status = Outcome.Ok(StatusResponse(StatusResponse.WAITING))
        f.resend()
        runCurrent()
        val w = f.state.value as LoginState.Waiting
        assertEquals("token-2", w.start.token)
        assertEquals(600L, w.secondsLeft)
    }

    @Test
    fun resendErrorStaysOnTheWaitingScreen() = runTest {
        val f = flow()
        waiting(f)
        auth.startResults.addLast(Outcome.Fail(ApiError(429, ApiError.TOO_MANY)))
        f.resend()
        runCurrent()
        val w = f.state.value as LoginState.Waiting
        assertEquals(LoginError.TooMany, w.error)
        assertFalse(w.sending)
    }

    @Test
    fun resendStopsPollingTheOldToken() = runTest {
        val f = flow()
        waiting(f)
        f.resend()
        runCurrent()
        auth.polls.clear()
        advanceTimeBy(4_001)
        assertTrue(auth.polls.isNotEmpty())
        assertTrue(auth.polls.all { it == "token-2" })
    }

    @Test
    fun changeNumberGoesBackAndStopsPolling() = runTest {
        val f = flow()
        waiting(f)
        f.changeNumber()
        assertEquals(LoginState.EnterPhone(phone = "9812345678"), f.state.value)
        val polls = auth.polls.size
        advanceTimeBy(10_000)
        assertEquals(polls, auth.polls.size)
    }

    @Test
    fun checkNowPollsAtOnce() = runTest {
        val f = flow()
        waiting(f)
        f.checkNow()
        runCurrent()
        assertEquals(1, auth.polls.size)
    }

    @Test
    fun restartReturnsToThePhoneWithAnError() = runTest {
        val f = flow()
        waiting(f)
        f.restart(LoginError.Server)
        assertEquals(LoginState.EnterPhone("9812345678", LoginError.Server), f.state.value)
    }

    @Test
    fun checkNowWaitsForTheStatusCallInFlight() = runTest {
        val f = flow()
        waiting(f)
        val gate = CompletableDeferred<Unit>()
        auth.gate = gate
        advanceTimeBy(2_001)
        assertEquals(1, auth.polls.size)
        f.checkNow()
        runCurrent()
        assertEquals("no second call while one is open", 1, auth.polls.size)
        val first = StatusResponse(StatusResponse.VERIFIED, shopId = 7, memberId = 3, role = "owner", session = "s1", signedIn = true)
        auth.status = Outcome.Ok(first)
        gate.complete(Unit)
        runCurrent()
        assertEquals(LoginState.Verified("9812345678", first), f.state.value)
        assertEquals("the waiting check sees it is over", 1, auth.polls.size)
    }

    @Test
    fun restartAfterVerifiedKeepsThePhone() = runTest {
        val f = flow()
        waiting(f)
        auth.status = Outcome.Ok(StatusResponse(StatusResponse.VERIFIED, shopId = 7, memberId = 3, role = "owner"))
        advanceTimeBy(2_001)
        assertTrue(f.state.value is LoginState.Verified)
        f.restart(LoginError.NoSession)
        assertEquals(LoginState.EnterPhone("9812345678", LoginError.NoSession), f.state.value)
    }

    @Test
    fun noSessionMapsToItsOwnMessage() {
        assertEquals(LoginError.NoSession, ApiError(0, ApiError.NO_SESSION).toLoginError())
    }

    @Test
    fun startSendsKannadaOrTamil() = runTest {
        for (code in listOf("kn", "ta")) {
            auth.starts.clear()
            val f = LoginFlow(scope = backgroundScope, auth = auth, lang = { code }, now = { testScheduler.currentTime })
            f.onPhoneChange("9812345678")
            f.submit()
            runCurrent()
            assertEquals(listOf("9812345678" to code), auth.starts)
        }
    }
}
