package com.kayadukaan.app.ui.contacts

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kayadukaan.app.data.contacts.NumberChoice
import com.kayadukaan.app.data.contacts.NumberFill
import com.kayadukaan.app.data.contacts.PhoneContact
import com.kayadukaan.app.data.contacts.Saved
import com.kayadukaan.app.data.session.SessionRepository
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class ContactsUi(
    val allowed: Boolean = false,
    val working: Boolean = false,
    /** Numbers saved on their own because one contact fitted. */
    val filled: Int = 0,
    /** Khatas several contacts fit, for the owner to choose from. */
    val choices: List<NumberChoice> = emptyList(),
    /** A khata whose chosen number is another khata's, and that khata's name. */
    val taken: Map<Long, String> = emptyMap(),
    val saving: Long? = null,
    val failed: Boolean = false,
)

/**
 * The list after the owner allows contacts: every khata without a number is matched in one go,
 * single fits are saved on their own, and names that several contacts fit wait here as one list.
 */
class ContactsViewModel(private val fill: NumberFill, private val sessions: SessionRepository) : ViewModel() {
    private val _ui = MutableStateFlow(ContactsUi())
    val ui: StateFlow<ContactsUi> = _ui.asStateFlow()

    private var ran = false

    /** Told the permission each time the screen comes back; matches once it is allowed. */
    fun allowed(now: Boolean) {
        _ui.update { it.copy(allowed = now) }
        if (!now || ran) return
        ran = true
        _ui.update { it.copy(working = true, failed = false) }
        viewModelScope.launch {
            val shopId = sessions.session.first()?.shopId
            val r = shopId?.let { fill.all(it) }
            _ui.update {
                it.copy(
                    working = false,
                    filled = r?.filled ?: 0,
                    choices = r?.choices.orEmpty(),
                    failed = r == null || r.failed,
                )
            }
        }
    }

    fun choose(choice: NumberChoice, contact: PhoneContact) {
        if (_ui.value.saving != null) return
        val id = choice.customer.id
        _ui.update { it.copy(saving = id, taken = it.taken - id, failed = false) }
        viewModelScope.launch {
            val shopId = sessions.session.first()?.shopId ?: return@launch
            when (val r = fill.save(shopId, id, contact.phone)) {
                Saved.Ok -> _ui.update { u -> u.copy(saving = null, filled = u.filled + 1, choices = u.choices.filter { it.customer.id != id }) }
                is Saved.Taken -> _ui.update { it.copy(saving = null, taken = it.taken + (id to r.name)) }
                is Saved.Failed -> _ui.update { it.copy(saving = null, failed = true) }
            }
        }
    }

    /** "None of these": the khata keeps no number, and Kaya asks on WhatsApp at its first reminder. */
    fun none(choice: NumberChoice) {
        _ui.update { u -> u.copy(choices = u.choices.filter { it.customer.id != choice.customer.id }, taken = u.taken - choice.customer.id) }
    }
}
