package com.kayadukaan.app.data.contacts

import android.content.ContentResolver
import android.provider.ContactsContract
import com.kayadukaan.app.data.auth.Phone
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

/** One number from the phone book, as the 10-digit mobile Kaya can message. */
data class PhoneContact(val name: String, val phone: String)

/** Reads the phone book. What it returns is kept in memory only and never leaves the phone. */
fun interface ContactsSource {
    suspend fun load(): List<PhoneContact>
}

class DeviceContacts(private val resolver: ContentResolver) : ContactsSource {
    override suspend fun load(): List<PhoneContact> = withContext(Dispatchers.IO) {
        val projection = arrayOf(
            ContactsContract.CommonDataKinds.Phone.DISPLAY_NAME_PRIMARY,
            ContactsContract.CommonDataKinds.Phone.NUMBER,
        )
        val out = LinkedHashSet<PhoneContact>()
        resolver.query(ContactsContract.CommonDataKinds.Phone.CONTENT_URI, projection, null, null, null)?.use { c ->
            while (c.moveToNext()) {
                val name = c.getString(0)?.trim().orEmpty()
                val phone = c.getString(1)?.let(Phone::normalize) ?: continue
                if (name.isNotEmpty()) out += PhoneContact(name, phone)
            }
        }
        out.sortedBy { it.name.lowercase() }
    }
}
