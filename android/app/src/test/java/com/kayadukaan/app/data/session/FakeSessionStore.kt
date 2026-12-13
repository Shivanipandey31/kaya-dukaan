package com.kayadukaan.app.data.session

import kotlinx.coroutines.flow.MutableStateFlow

class FakeSessionStore : SessionStore {
    override val session = MutableStateFlow<Session?>(null)

    override suspend fun save(session: Session) {
        this.session.value = session
    }

    override suspend fun clear() {
        session.value = null
    }
}
