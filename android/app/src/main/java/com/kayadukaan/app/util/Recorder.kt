package com.kayadukaan.app.util

import android.content.Context
import android.media.MediaRecorder
import android.os.Build
import java.io.File

/** Records a voice note as AAC in an MP4 file, which the server sends to Whisper as .m4a. */
class Recorder(private val context: Context) {
    private var recorder: MediaRecorder? = null
    private var file: File? = null

    val recording get() = recorder != null

    fun start(): Boolean {
        stop()
        val out = File(context.cacheDir, "note.m4a")
        val r = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) MediaRecorder(context) else @Suppress("DEPRECATION") MediaRecorder()
        return try {
            r.setAudioSource(MediaRecorder.AudioSource.MIC)
            r.setOutputFormat(MediaRecorder.OutputFormat.MPEG_4)
            r.setAudioEncoder(MediaRecorder.AudioEncoder.AAC)
            r.setAudioSamplingRate(16_000)
            r.setAudioEncodingBitRate(64_000)
            r.setOutputFile(out.absolutePath)
            r.prepare()
            r.start()
            recorder = r
            file = out
            true
        } catch (e: Exception) {
            r.release()
            false
        }
    }

    /** Stops and returns the note, or null when nothing usable was recorded. */
    fun stop(): File? {
        val r = recorder ?: return null
        recorder = null
        val ok = runCatching { r.stop() }.isSuccess
        r.release()
        return file?.takeIf { ok && it.length() > 0 }
    }

    companion object {
        const val MIME = "audio/mp4"
    }
}
