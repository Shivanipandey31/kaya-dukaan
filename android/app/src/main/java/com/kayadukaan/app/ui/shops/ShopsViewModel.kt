package com.kayadukaan.app.ui.shops

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kayadukaan.app.data.api.ApiError
import com.kayadukaan.app.data.api.MyShop
import com.kayadukaan.app.data.api.Outcome
import com.kayadukaan.app.data.session.Session
import com.kayadukaan.app.data.session.SessionRepository
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

/** What went wrong adding a shop, said under the name field. */
enum class AddProblem { Empty, Long, Bad, Taken, TooMany, Slow, Network, Server }

data class ShopsUi(
    val loading: Boolean = true,
    val failed: Boolean = false,
    val shops: List<MyShop> = emptyList(),
    /** The shop open on this phone, 0 before one is. */
    val openId: Long = 0,
    /** The "which shop?" list is up: the number has several and none was picked here. */
    val asking: Boolean = false,
    /** The shop this phone had open is no longer the number's. */
    val lost: Boolean = false,
    /** The add-shop popup is up. */
    val adding: Boolean = false,
    val name: String = "",
    val saving: Boolean = false,
    val problem: AddProblem? = null,
) {
    val open: MyShop? get() = shops.firstOrNull { it.id == openId }
}

sealed interface ShopsEvent {
    /**
     * [shop] is now open on this phone; [added] when it was just made, [lost] when it opened because
     * the number was taken out of the shop open before.
     */
    data class Opened(val shop: MyShop, val added: Boolean = false, val lost: Boolean = false) : ShopsEvent
}

/**
 * The number's shops: the "which shop?" list after sign-in, the switcher at the top of Home, and
 * the add-shop popup. One sign-in covers them all; switching only changes the shop this phone opens.
 */
class ShopsViewModel(private val sessions: SessionRepository) : ViewModel() {
    private val _ui = MutableStateFlow(ShopsUi())
    val ui: StateFlow<ShopsUi> = _ui.asStateFlow()

    private val _events = Channel<ShopsEvent>(Channel.BUFFERED)
    val events = _events.receiveAsFlow()

    /**
     * Loads the list. With [choose] (the screen after sign-in) a shop opens by itself when it can:
     * the one picked before on this phone if the number is still in it, else the only one; with
     * several and none picked, the list asks.
     */
    fun load(choose: Boolean = false) {
        _ui.update { it.copy(loading = true, failed = false) }
        viewModelScope.launch {
            val s = sessions.session.first()
            when (val r = sessions.shops()) {
                is Outcome.Fail -> _ui.update { it.copy(loading = false, failed = true) }
                is Outcome.Ok -> {
                    val shops = r.value.shops
                    val open = s?.takeIf { it.picked }?.shopId ?: 0
                    val lost = open != 0L && shops.none { it.id == open }
                    _ui.update { it.copy(loading = false, shops = shops, openId = s?.shopId ?: 0, lost = lost) }
                    if (!choose) return@launch
                    val pick = firstShop(shops, s)
                    if (pick != null) {
                        openShop(pick)
                    } else {
                        _ui.update { it.copy(asking = true) }
                    }
                }
            }
        }
    }

    /** Opens [shop] on this phone; the screen then starts Home over in it. */
    fun pick(shop: MyShop) {
        if (shop.id == _ui.value.openId && !_ui.value.asking) return
        viewModelScope.launch { openShop(shop) }
    }

    private suspend fun openShop(shop: MyShop, added: Boolean = false) {
        val lost = _ui.value.lost && _ui.value.asking.not()
        sessions.open(shop)
        _ui.update { it.copy(openId = shop.id, asking = false, lost = false) }
        _events.send(ShopsEvent.Opened(shop, added, lost))
    }

    fun startAdding() = _ui.update { it.copy(adding = true, name = "", problem = null, saving = false) }

    /** Closing the popup makes nothing. */
    fun cancelAdding() = _ui.update { it.copy(adding = false, name = "", problem = null) }

    fun setName(name: String) = _ui.update { it.copy(name = name, problem = null) }

    fun add() {
        val ui = _ui.value
        if (ui.saving) return
        val name = ui.name.trim()
        val early = when {
            name.isEmpty() -> AddProblem.Empty
            name.codePointCount(0, name.length) > NAME_MAX -> AddProblem.Long
            else -> null
        }
        if (early != null) {
            _ui.update { it.copy(problem = early) }
            return
        }
        _ui.update { it.copy(saving = true, problem = null) }
        viewModelScope.launch {
            when (val r = sessions.addShop(name)) {
                is Outcome.Ok -> {
                    _ui.update { it.copy(saving = false, adding = false, name = "", shops = it.shops + r.value) }
                    openShop(r.value, added = true)
                }
                is Outcome.Fail -> _ui.update { it.copy(saving = false, problem = problemOf(r.error)) }
            }
        }
    }

    companion object {
        /** The server's longest shop name, in letters. */
        const val NAME_MAX = 60

        /**
         * The shop that opens without asking: the one picked on this phone before, while the number
         * is still in it, else the number's only shop; null means ask.
         */
        fun firstShop(shops: List<MyShop>, session: Session?): MyShop? {
            session?.takeIf { it.picked }?.let { s -> shops.firstOrNull { it.id == s.shopId }?.let { return it } }
            return shops.singleOrNull()
        }

        fun problemOf(e: ApiError): AddProblem = when {
            e.isNetwork -> AddProblem.Network
            e.code == ApiError.NAME_EMPTY -> AddProblem.Empty
            e.code == ApiError.NAME_LONG -> AddProblem.Long
            e.code == ApiError.NAME_BAD -> AddProblem.Bad
            e.code == ApiError.NAME_TAKEN -> AddProblem.Taken
            e.code == ApiError.TOO_MANY_SHOPS -> AddProblem.TooMany
            e.code == ApiError.TOO_MANY -> AddProblem.Slow
            else -> AddProblem.Server
        }
    }
}
