package com.kayadukaan.app.ui.login

import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.OtpStartResponse
import com.kayadukaan.app.data.api.Outcome
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.ExperimentalCoroutinesApi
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
    private var lang = "hi"

    private fun TestScope.flow() = LoginFlow(scope = backgroundScope, auth = auth, lang = { lang })

    private fun TestScope.codeStep(f: LoginFlow): LoginState.EnterCode {
        f.onPhoneChange("+91 98000 00047")
        f.submit()
        runCurrent()
        return f.state.value as LoginState.EnterCode
    }

    private fun fail(status: Int, code: String, retryAfter: Long? = null, triesLeft: Int? = null) =
        Outcome.Fail(ApiError(status, code, retryAfter = retryAfter, triesLeft = triesLeft))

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
    fun startSendsTheNormalizedPhoneAndLanguageAndShowsTheCodeStep() = runTest {
        lang = "ta"
        val s = codeStep(flow())
        assertEquals(listOf("9800000047" to "ta"), auth.starts)
        assertEquals("9800000047", s.phone)
        assertEquals("", s.code)
        assertEquals(60L, s.resendIn)
    }

    @Test
    fun aSecondTapWhileSendingAsksOnce() = runTest {
        val f = flow()
        f.onPhoneChange("9800000047")
        f.submit()
        f.submit()
        runCurrent()
        assertEquals(1, auth.starts.size)
    }

    @Test
    fun startErrorsStayOnThePhoneStepWithTheirOwnMessage() = runTest {
        for ((err, want) in listOf(
            fail(400, ApiError.BAD_PHONE) to LoginError.BadPhone,
            fail(429, ApiError.WAIT, retryAfter = 40) to LoginError.Wait,
            fail(429, ApiError.TOO_MANY) to LoginError.TooMany,
            fail(503, ApiError.BUSY) to LoginError.Busy,
            fail(503, ApiError.WHATSAPP_OFF) to LoginError.WhatsAppOff,
            fail(503, ApiError.SEND_FAILED) to LoginError.SendFailed,
            fail(0, ApiError.NETWORK) to LoginError.Network,
            fail(500, "http_500") to LoginError.Server,
        )) {
            auth.startResults.addLast(err)
            val f = flow()
            f.onPhoneChange("9800000047")
            f.submit()
            runCurrent()
            val s = f.state.value as LoginState.EnterPhone
            assertEquals(want, s.error)
            assertFalse(s.sending)
        }
    }

    @Test
    fun theResendCountdownTicksDownAndThenAllowsANewCode() = runTest {
        val f = flow()
        codeStep(f)
        f.resend()
        runCurrent()
        assertEquals("no resend during the countdown", 1, auth.starts.size)
        advanceTimeBy(30_000)
        runCurrent()
        assertEquals(30L, (f.state.value as LoginState.EnterCode).resendIn)
        advanceTimeBy(30_000)
        runCurrent()
        assertEquals(0L, (f.state.value as LoginState.EnterCode).resendIn)
        f.resend()
        runCurrent()
        assertEquals(2, auth.starts.size)
        assertEquals(60L, (f.state.value as LoginState.EnterCode).resendIn)
    }

    @Test
    fun aResendThatMustWaitCountsDownTheServersWait() = runTest {
        auth.startResults.addLast(Outcome.Ok(OtpStartResponse(sent = true, resendAfter = 0)))
        auth.startResults.addLast(fail(429, ApiError.WAIT, retryAfter = 25))
        val f = flow()
        codeStep(f)
        f.resend()
        runCurrent()
        val s = f.state.value as LoginState.EnterCode
        assertEquals(LoginError.Wait, s.error)
        assertEquals(25L, s.resendIn)
        assertFalse(s.sending)
        advanceTimeBy(25_000)
        runCurrent()
        assertEquals(0L, (f.state.value as LoginState.EnterCode).resendIn)
    }

    @Test
    fun aDailyCapOnResendDoesNotCountDownForHours() = runTest {
        auth.startResults.addLast(Outcome.Ok(OtpStartResponse(sent = true, resendAfter = 0)))
        auth.startResults.addLast(fail(429, ApiError.TOO_MANY, retryAfter = 40_000))
        val f = flow()
        codeStep(f)
        f.resend()
        runCurrent()
        val s = f.state.value as LoginState.EnterCode
        assertEquals(LoginError.TooMany, s.error)
        assertEquals(0L, s.resendIn)
    }

    @Test
    fun sixDigitsVerifyOnTheirOwnAndAPastedLineIsCleaned() = runTest {
        val f = flow()
        codeStep(f)
        f.onCodeChange("48291")
        runCurrent()
        assertTrue(auth.verifies.isEmpty())
        f.onCodeChange("Your Kaya Dukaan OTP: *४८२ ९१३*")
        runCurrent()
        assertEquals(listOf("9800000047" to "482913"), auth.verifies)
        assertTrue(f.state.value is LoginState.Verified)
    }

    @Test
    fun verifyWithAShortCodeSaysSoWithoutTheServer() = runTest {
        val f = flow()
        codeStep(f)
        f.onCodeChange("123")
        f.verify()
        runCurrent()
        assertEquals(LoginError.BadCode, (f.state.value as LoginState.EnterCode).error)
        assertTrue(auth.verifies.isEmpty())
    }

    @Test
    fun aWrongCodeShowsTheTriesLeftAndClearsTheBoxes() = runTest {
        auth.verifyResults.addLast(fail(400, ApiError.WRONG_CODE, triesLeft = 3))
        val f = flow()
        codeStep(f)
        f.onCodeChange("000000")
        runCurrent()
        val s = f.state.value as LoginState.EnterCode
        assertEquals(LoginError.WrongCode, s.error)
        assertEquals(3, s.triesLeft)
        assertEquals("", s.code)
        assertFalse(s.verifying)
        f.onCodeChange("4")
        assertNull("typing again clears the error", (f.state.value as LoginState.EnterCode).error)
    }

    @Test
    fun verifyErrorsMapToTheirMessages() = runTest {
        for ((err, want) in listOf(
            fail(429, ApiError.TOO_MANY_TRIES) to LoginError.TooManyTries,
            fail(410, ApiError.CODE_EXPIRED) to LoginError.CodeExpired,
            fail(400, ApiError.BAD_CODE) to LoginError.BadCode,
            fail(429, ApiError.TOO_MANY) to LoginError.TooMany,
            fail(400, ApiError.BAD_PHONE) to LoginError.BadPhone,
        )) {
            auth.verifyResults.addLast(err)
            val f = flow()
            codeStep(f)
            f.onCodeChange("482913")
            runCurrent()
            assertEquals(want, (f.state.value as LoginState.EnterCode).error)
        }
    }

    @Test
    fun aNetworkErrorKeepsTheCodeToTryAgain() = runTest {
        auth.verifyResults.addLast(fail(0, ApiError.NETWORK))
        val f = flow()
        codeStep(f)
        f.onCodeChange("482913")
        runCurrent()
        val s = f.state.value as LoginState.EnterCode
        assertEquals(LoginError.Network, s.error)
        assertEquals("482913", s.code)
        f.verify()
        runCurrent()
        assertTrue(f.state.value is LoginState.Verified)
    }

    @Test
    fun oneVerifyAtATime() = runTest {
        auth.gate = CompletableDeferred()
        val f = flow()
        codeStep(f)
        f.onCodeChange("482913")
        runCurrent()
        assertTrue((f.state.value as LoginState.EnterCode).verifying)
        f.verify()
        f.onCodeChange("111111")
        runCurrent()
        assertEquals(1, auth.verifies.size)
        auth.gate!!.complete(Unit)
        runCurrent()
        assertTrue(f.state.value is LoginState.Verified)
    }

    @Test
    fun changeNumberGoesBackWithTheNumberAndAnAnswerAfterwardsIsIgnored() = runTest {
        auth.gate = CompletableDeferred()
        val f = flow()
        codeStep(f)
        f.onCodeChange("482913")
        runCurrent()
        f.changeNumber()
        assertEquals("9800000047", (f.state.value as LoginState.EnterPhone).phone)
        auth.gate!!.complete(Unit)
        runCurrent()
        assertTrue(f.state.value is LoginState.EnterPhone)
    }

    @Test
    fun verifiedCarriesTheSignInForTheSession() = runTest {
        auth.verifyResults.addLast(Outcome.Ok(FakeAuth.signedIn(new = true, link = true)))
        val f = flow()
        codeStep(f)
        f.onCodeChange("482913")
        runCurrent()
        val v = f.state.value as LoginState.Verified
        assertEquals("sess", v.signedIn.session)
        assertTrue(needsLink(v))
    }

    @Test
    fun onlyAnOwnerWhoseShopHasNoWhatsAppGetsTheLinkStep() {
        assertTrue(needsLink(LoginState.Verified("9800000047", FakeAuth.signedIn(link = true))))
        assertFalse("WhatsApp already linked or chatting", needsLink(LoginState.Verified("9800000047", FakeAuth.signedIn(link = false))))
        assertFalse("a new shop the server did not ask about", needsLink(LoginState.Verified("9800000047", FakeAuth.signedIn(new = true))))
        assertFalse("a helper", needsLink(LoginState.Verified("9800000047", FakeAuth.signedIn(role = "helper", link = true))))
    }

    @Test
    fun restartReturnsToThePhoneWithAnError() = runTest {
        val f = flow()
        codeStep(f)
        f.restart(LoginError.NoSession)
        val s = f.state.value as LoginState.EnterPhone
        assertEquals(LoginError.NoSession, s.error)
        assertEquals("9800000047", s.phone)
    }

    @Test
    fun codeDigitsKeepsSixDigitsFromAnyScript() {
        assertEquals("482913", codeDigits("482-913"))
        assertEquals("482913", codeDigits("४८२९१३"))
        assertEquals("123456", codeDigits("12345678"))
        assertEquals("", codeDigits("KAYA"))
    }

    @Test
    fun anUnknown429IsTooManyAndOtherCodesAreServer() {
        assertEquals(LoginError.TooMany, ApiError(429, "http_429").toLoginError())
        assertEquals(LoginError.Server, ApiError(502, "http_502").toLoginError())
        assertEquals(LoginError.NoSession, ApiError(0, ApiError.NO_SESSION).toLoginError())
    }
}
