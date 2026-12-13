package com.kayadukaan.app.data.api

import kotlinx.serialization.json.Json
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory
import java.util.concurrent.TimeUnit

/**
 * Adds the session as a Bearer token and reports a 401 from a logged-in call, with the token it
 * carried. Signing in again is not one: its answers are about the code, not the session.
 */
class AuthInterceptor(
    private val token: () -> String?,
    private val onLoggedOut: (String) -> Unit,
) : Interceptor {
    override fun intercept(chain: Interceptor.Chain): okhttp3.Response {
        val t = token()
        val req = chain.request().let { r ->
            if (t.isNullOrEmpty()) r else r.newBuilder().header("Authorization", "Bearer $t").build()
        }
        val res = chain.proceed(req)
        if (res.code == 401 && !t.isNullOrEmpty() && !req.url.encodedPath.startsWith("/api/auth/otp/")) {
            onLoggedOut(t)
        }
        return res
    }
}

fun baseClient(auth: AuthInterceptor): OkHttpClient = OkHttpClient.Builder()
    .addInterceptor(auth)
    .connectTimeout(10, TimeUnit.SECONDS)
    .readTimeout(60, TimeUnit.SECONDS)
    .writeTimeout(60, TimeUnit.SECONDS)
    .build()

fun normalizeBaseUrl(url: String): String = url.trim().trimEnd('/') + "/"

fun kayaApi(baseUrl: String, client: OkHttpClient, json: Json = KayaJson): KayaApi = Retrofit.Builder()
    .baseUrl(normalizeBaseUrl(baseUrl))
    .client(client)
    .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
    .build()
    .create(KayaApi::class.java)
