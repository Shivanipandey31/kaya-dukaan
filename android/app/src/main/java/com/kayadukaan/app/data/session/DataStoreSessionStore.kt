package com.kayadukaan.app.data.session

import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import com.kayadukaan.app.data.api.KayaJson
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flowOn
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.withContext

class DataStoreSessionStore(
    private val store: DataStore<Preferences>,
    private val cipher: KeystoreCipher,
) : SessionStore {
    private val key = stringPreferencesKey("session")

    override val session: Flow<Session?> = store.data.map { prefs ->
        prefs[key]?.let { enc ->
            cipher.decrypt(enc)?.let { runCatching { KayaJson.decodeFromString(Session.serializer(), it) }.getOrNull() }
        }
    }.flowOn(Dispatchers.Default)

    override suspend fun save(session: Session) {
        val enc = withContext(Dispatchers.Default) {
            cipher.encrypt(KayaJson.encodeToString(Session.serializer(), session))
        }
        store.edit { it[key] = enc }
    }

    override suspend fun clear() {
        store.edit { it.remove(key) }
    }
}
