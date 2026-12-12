package com.kayadukaan.app.ui.home

import android.Manifest
import android.content.ActivityNotFoundException
import android.content.Intent
import android.content.pm.PackageManager
import android.speech.RecognizerIntent
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.Send
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.Mic
import androidx.compose.material.icons.filled.Stop
import androidx.compose.material3.AssistChip
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilledIconButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SecondaryTabRow
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Surface
import androidx.compose.material3.Tab
import androidx.compose.material3.Text
import androidx.compose.material3.TextField
import androidx.compose.material3.TextFieldDefaults
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kayadukaan.app.R
import com.kayadukaan.app.data.api.Reply
import com.kayadukaan.app.ui.theme.SaffronGradient
import com.kayadukaan.app.util.Lang
import com.kayadukaan.app.util.Recorder
import kotlinx.coroutines.launch

private enum class Tab { Khata, Ledger, Chat }

@OptIn(ExperimentalMaterial3Api::class, ExperimentalFoundationApi::class)
@Composable
fun HomeScreen(vm: HomeViewModel, onSettings: () -> Unit) {
    val ui by vm.ui.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val resources = LocalResources.current
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    var tab by rememberSaveable { mutableStateOf(Tab.Khata) }
    var open by rememberSaveable { mutableLongStateOf(0L) }
    var text by rememberSaveable { mutableStateOf("") }
    val recorder = remember { Recorder(context.applicationContext) }
    var recording by remember { mutableStateOf(false) }
    val listState = rememberLazyListState()

    fun say(msg: Int) = scope.launch { snackbar.showSnackbar(resources.getString(msg)) }

    LaunchedEffect(vm) {
        vm.notices.collect { n ->
            snackbar.showSnackbar(
                resources.getString(
                    when (n) {
                        HomeNotice.LoadFailed -> R.string.load_failed
                        HomeNotice.VoiceFailed -> R.string.voice_failed
                        HomeNotice.NoVoiceKey -> R.string.voice_no_key
                        HomeNotice.Network -> R.string.error_network
                        HomeNotice.NotYourShop -> R.string.error_not_your_shop
                        HomeNotice.Server -> R.string.error_server
                    },
                ),
            )
        }
    }
    DisposableEffect(Unit) { onDispose { recorder.stop()?.delete() } }
    LifecycleEventEffect(Lifecycle.Event.ON_STOP) {
        if (recording) {
            recording = false
            recorder.stop()?.delete()
        }
    }
    LifecycleStartEffect(vm) {
        vm.startLive()
        onStopOrDispose { vm.stopLive() }
    }

    fun startRecording() {
        recording = recorder.start()
        if (!recording) say(R.string.mic_failed)
    }

    val askMic = rememberLauncherForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        if (granted) startRecording() else say(R.string.mic_permission)
    }
    val speech = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { res ->
        res.data?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)?.firstOrNull()?.let(vm::send)
    }

    fun onMic() {
        if (ui.busy) return
        if (recording) {
            recording = false
            val file = recorder.stop()
            if (file != null) vm.sendVoice(file, Recorder.MIME) else say(R.string.mic_failed)
            return
        }
        if (!ui.serverVoice) {
            val intent = Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH)
                .putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
                .putExtra(RecognizerIntent.EXTRA_LANGUAGE, if (Lang.current() == Lang.HI) "hi-IN" else "en-IN")
            try {
                speech.launch(intent)
            } catch (_: ActivityNotFoundException) {
                say(R.string.mic_unavailable)
            }
            return
        }
        if (ContextCompat.checkSelfPermission(context, Manifest.permission.RECORD_AUDIO) == PackageManager.PERMISSION_GRANTED) {
            startRecording()
        } else {
            askMic.launch(Manifest.permission.RECORD_AUDIO)
        }
    }

    val data = ui.data
    LaunchedEffect(tab, data?.messages?.lastOrNull()?.id) {
        if (tab == Tab.Chat && data != null && data.messages.isNotEmpty()) {
            listState.animateScrollToItem(listState.layoutInfo.totalItemsCount.coerceAtLeast(1) - 1)
        }
    }

    Scaffold(
        snackbarHost = { SnackbarHost(snackbar) },
        containerColor = MaterialTheme.colorScheme.background,
        contentWindowInsets = androidx.compose.foundation.layout.WindowInsets(0),
        bottomBar = {
            Column(
                Modifier
                    .background(MaterialTheme.colorScheme.background)
                    .navigationBarsPadding()
                    .imePadding(),
            ) {
                ReplyPanel(ui.busy, ui.pending, ui.reply, onOption = vm::send, onClose = vm::dismissReply)
                InputBar(
                    text = text,
                    onText = { text = it },
                    onSend = {
                        vm.send(text)
                        text = ""
                    },
                    busy = ui.busy,
                    recording = recording,
                    onMic = ::onMic,
                )
            }
        },
    ) { padding ->
        PullToRefreshBox(
            isRefreshing = ui.refreshing,
            onRefresh = vm::refresh,
            modifier = Modifier
                .fillMaxSize()
                .padding(padding),
        ) {
            LazyColumn(state = listState, modifier = Modifier.fillMaxSize()) {
                item(key = "header") {
                    Box {
                        HomeHeader(data?.shop, ui.live, onSettings)
                        StatsRow(
                            data?.today ?: com.kayadukaan.app.data.api.DaySummary(),
                            Modifier
                                .align(Alignment.BottomCenter)
                                .padding(horizontal = 16.dp)
                                .offset(y = 40.dp),
                        )
                    }
                    Spacer(Modifier.height(52.dp))
                }
                stickyHeader(key = "tabs") {
                    SecondaryTabRow(
                        selectedTabIndex = tab.ordinal,
                        containerColor = MaterialTheme.colorScheme.background,
                    ) {
                        Tab.entries.forEach { t ->
                            Tab(
                                selected = tab == t,
                                onClick = { tab = t },
                                text = {
                                    Text(
                                        stringResource(
                                            when (t) {
                                                Tab.Khata -> R.string.tab_khata
                                                Tab.Ledger -> R.string.tab_ledger
                                                Tab.Chat -> R.string.tab_chat
                                            },
                                        ),
                                    )
                                },
                            )
                        }
                    }
                }
                if (data == null) {
                    item(key = "loading") {
                        Box(Modifier.fillMaxWidth().padding(40.dp), contentAlignment = Alignment.Center) {
                            if (ui.loading) CircularProgressIndicator() else EmptyNote(stringResource(R.string.load_failed))
                        }
                    }
                    return@LazyColumn
                }
                when (tab) {
                    Tab.Khata -> {
                        item(key = "overdue") { OverdueNote(data.today.overdue.size) }
                        if (data.customers.isEmpty()) item(key = "empty") { EmptyNote(stringResource(R.string.empty_customers)) }
                        items(data.customers, key = { "c" + it.id }) { c ->
                            CustomerRow(
                                c = c,
                                expanded = open == c.id,
                                entries = data.entries.filter { it.customerId == c.id && it.undoneAt == null }.take(5),
                                onClick = { open = if (open == c.id) 0L else c.id },
                            )
                        }
                    }
                    Tab.Ledger -> {
                        if (data.entries.isEmpty()) item(key = "empty") { EmptyNote(stringResource(R.string.empty_ledger)) }
                        items(data.entries, key = { "e" + it.id }) { e -> EntryRow(e, flash = e.id == ui.flashEntryId) }
                    }
                    Tab.Chat -> {
                        if (data.messages.isEmpty()) {
                            item(key = "empty") {
                                EmptyNote(stringResource(if (data.shop.onboarded) R.string.empty_chat else R.string.empty_setup))
                            }
                        }
                        items(data.messages, key = { "m" + it.id }) { m -> MessageBubble(m) }
                    }
                }
                item(key = "end") { Spacer(Modifier.height(16.dp)) }
            }
        }
    }
}

@Composable
private fun ReplyPanel(busy: Boolean, pending: String?, reply: Reply?, onOption: (String) -> Unit, onClose: () -> Unit) {
    AnimatedVisibility(
        visible = busy || reply != null,
        enter = slideInVertically { it } + fadeIn(),
        exit = slideOutVertically { it } + fadeOut(),
    ) {
        Card(
            modifier = Modifier
                .fillMaxWidth()
                .padding(horizontal = 12.dp, vertical = 6.dp),
            shape = MaterialTheme.shapes.large,
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest),
            elevation = CardDefaults.cardElevation(defaultElevation = 6.dp),
        ) {
            Row(Modifier.padding(14.dp), verticalAlignment = Alignment.Top) {
                Box(
                    Modifier
                        .size(36.dp)
                        .clip(CircleShape)
                        .background(SaffronGradient),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(Icons.Filled.Mic, contentDescription = null, tint = Color.White, modifier = Modifier.size(20.dp))
                }
                Spacer(Modifier.size(12.dp))
                Column(Modifier.weight(1f)) {
                    Text(stringResource(R.string.kaya_name), style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
                    if (busy) {
                        if (!pending.isNullOrBlank() && pending != "…") {
                            Text("“$pending”", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                        }
                        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(top = 4.dp)) {
                            CircularProgressIndicator(Modifier.size(16.dp), strokeWidth = 2.dp)
                            Spacer(Modifier.size(8.dp))
                            Text(stringResource(R.string.mic_busy), style = MaterialTheme.typography.bodyMedium)
                        }
                    } else if (reply != null) {
                        Text(reply.text, style = MaterialTheme.typography.bodyLarge)
                        entryCardOf(reply.card)?.let {
                            Spacer(Modifier.height(8.dp))
                            EntryCardView(it)
                        }
                        if (reply.options.isNotEmpty()) {
                            Row(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(top = 6.dp)) {
                                reply.options.take(3).forEach { o ->
                                    AssistChip(onClick = { onOption(o) }, label = { Text(o) })
                                }
                            }
                        }
                    }
                }
                if (!busy) {
                    IconButton(onClick = onClose, modifier = Modifier.size(32.dp)) {
                        Icon(Icons.Filled.Close, contentDescription = null, modifier = Modifier.size(18.dp))
                    }
                }
            }
        }
    }
}

@Composable
private fun InputBar(
    text: String,
    onText: (String) -> Unit,
    onSend: () -> Unit,
    busy: Boolean,
    recording: Boolean,
    onMic: () -> Unit,
) {
    Surface(color = MaterialTheme.colorScheme.background) {
        Row(
            Modifier
                .fillMaxWidth()
                .padding(start = 12.dp, end = 12.dp, top = 6.dp, bottom = 10.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            TextField(
                value = text,
                onValueChange = onText,
                placeholder = { Text(stringResource(if (recording) R.string.mic_stop else R.string.input_hint), maxLines = 1) },
                enabled = !recording,
                maxLines = 3,
                shape = CircleShape,
                colors = TextFieldDefaults.colors(
                    focusedIndicatorColor = Color.Transparent,
                    unfocusedIndicatorColor = Color.Transparent,
                    disabledIndicatorColor = Color.Transparent,
                    focusedContainerColor = MaterialTheme.colorScheme.surfaceContainerHigh,
                    unfocusedContainerColor = MaterialTheme.colorScheme.surfaceContainerHigh,
                    disabledContainerColor = MaterialTheme.colorScheme.surfaceContainerHigh,
                ),
                keyboardOptions = KeyboardOptions(imeAction = ImeAction.Send),
                keyboardActions = KeyboardActions(onSend = { if (text.isNotBlank()) onSend() }),
                trailingIcon = if (text.isNotBlank()) {
                    {
                        IconButton(onClick = onSend, enabled = !busy) {
                            Icon(Icons.AutoMirrored.Filled.Send, contentDescription = stringResource(R.string.input_send), tint = MaterialTheme.colorScheme.primary)
                        }
                    }
                } else {
                    null
                },
                modifier = Modifier.weight(1f),
            )
            Spacer(Modifier.size(10.dp))
            MicButton(recording = recording, busy = busy, onClick = onMic)
        }
    }
}

@Composable
private fun MicButton(recording: Boolean, busy: Boolean, onClick: () -> Unit) {
    val pulse = rememberInfiniteTransition(label = "mic")
    val ring by pulse.animateFloat(1f, 1.35f, infiniteRepeatable(tween(800), RepeatMode.Reverse), label = "ring")
    Box(contentAlignment = Alignment.Center, modifier = Modifier.size(64.dp)) {
        if (recording) {
            Box(
                Modifier
                    .size(56.dp)
                    .scale(ring)
                    .clip(CircleShape)
                    .background(MaterialTheme.colorScheme.error.copy(alpha = 0.25f)),
            )
        }
        FilledIconButton(
            onClick = onClick,
            enabled = !busy,
            modifier = Modifier
                .size(56.dp)
                .clip(CircleShape)
                .background(if (recording || busy) SolidColor(Color.Transparent) else SaffronGradient),
            colors = androidx.compose.material3.IconButtonDefaults.filledIconButtonColors(
                containerColor = if (recording) MaterialTheme.colorScheme.error else Color.Transparent,
                contentColor = Color.White,
                disabledContainerColor = MaterialTheme.colorScheme.surfaceVariant,
            ),
        ) {
            if (busy) {
                CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.5.dp)
            } else {
                Icon(
                    if (recording) Icons.Filled.Stop else Icons.Filled.Mic,
                    contentDescription = stringResource(if (recording) R.string.mic_stop else R.string.mic_start),
                    modifier = Modifier.size(28.dp),
                )
            }
        }
    }
}

