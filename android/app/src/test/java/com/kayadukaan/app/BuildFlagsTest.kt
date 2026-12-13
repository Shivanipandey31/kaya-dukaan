package com.kayadukaan.app

import org.junit.Assert.assertTrue
import org.junit.Test

class BuildFlagsTest {
    @Test
    fun aPlainBuildUsesTheRealSessionsApi() {
        assertTrue(BuildConfig.SESSIONS_API)
    }
}
