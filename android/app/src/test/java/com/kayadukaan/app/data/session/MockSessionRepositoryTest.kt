package com.kayadukaan.app.data.session

import com.kayadukaan.app.data.api.DeviceSession
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.api.SignedIn
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class MockSessionRepositoryTest {
    private val store = FakeSessionStore()
    private val repo = MockSessionRepository(store, device = "Pixel 7", now = { 1_000L }, newToken = { "mock-1" })
    private val verified = SignedIn(signedIn = true, shopId = 12, memberId = 34, role = "owner", new = true)

    @Test
    fun isMarkedAsMocked() {
        assertTrue(repo.mocked)
    }

    @Test
    fun signInSavesAMadeUpSessionFromTheVerifiedStatus() = runTest {
        val r = repo.signIn(verified)
        val s = (r as Outcome.Ok).value
        assertEquals(Session("mock-1", 12, 34, "owner", "Pixel 7", 1_000L, mock = true), s)
        assertEquals(s, store.session.value)
    }

    @Test
    fun signInKeepsARealSessionWhenTheServerSendsOne() = runTest {
        repo.signIn(verified.copy(session = "real-session"))
        assertEquals("real-session", store.session.value?.token)
    }

    @Test
    fun signInRefusesAnAnswerThatIsNotSignedIn() = runTest {
        assertTrue(repo.signIn(SignedIn(signedIn = false, shopId = 12)) is Outcome.Fail)
        assertTrue(repo.signIn(SignedIn(signedIn = true)) is Outcome.Fail)
        assertNull(store.session.value)
    }

    @Test
    fun meComesFromTheSession() = runTest {
        assertEquals(401, ((repo.me() as Outcome.Fail).error.status))
        repo.signIn(verified)
        val me = (repo.me() as Outcome.Ok).value
        assertEquals(12L, me.shopId)
        assertEquals("owner", me.role)
    }

    @Test
    fun devicesListThisPhoneAsCurrent() = runTest {
        assertTrue(repo.devices() is Outcome.Fail)
        repo.signIn(verified)
        val list = (repo.devices() as Outcome.Ok).value
        assertEquals(1, list.size)
        assertTrue(list[0].current)
        assertEquals("Pixel 7", list[0].device)
        assertEquals("app", list[0].client)
    }

    @Test
    fun removingAnotherDeviceKeepsThisOne() = runTest {
        repo.signIn(verified)
        repo.addOtherDevice(DeviceSession(id = "web-1", client = "web", device = "Chrome", current = true))
        val before = (repo.devices() as Outcome.Ok).value
        assertEquals(2, before.size)
        assertFalse("another device is never current", before[1].current)
        assertTrue(repo.removeDevice("web-1") is Outcome.Ok)
        assertEquals(1, (repo.devices() as Outcome.Ok).value.size)
        assertTrue(repo.removeDevice("web-1") is Outcome.Fail)
        assertEquals("mock-1", store.session.value?.token)
    }

    @Test
    fun removingThisDeviceLogsOut() = runTest {
        repo.signIn(verified)
        assertTrue(repo.removeDevice(MockSessionRepository.CURRENT_ID) is Outcome.Ok)
        assertNull(store.session.value)
    }

    @Test
    fun logoutClearsTheSession() = runTest {
        repo.signIn(verified)
        assertTrue(repo.logout() is Outcome.Ok)
        assertNull(store.session.value)
        assertTrue(repo.devices() is Outcome.Fail)
    }

    @Test
    fun forgetClearsTheSession() = runTest {
        repo.signIn(verified)
        repo.forget()
        assertNull(store.session.value)
    }

    @Test
    fun aMadeUpSessionCannotLinkWhatsApp() = runTest {
        repo.signIn(verified)
        assertTrue(repo.linkCode() is Outcome.Fail)
        assertTrue(repo.unlinkWhatsApp() is Outcome.Fail)
    }
}
