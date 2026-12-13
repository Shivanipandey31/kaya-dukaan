package com.kayadukaan.app.data.api

import okhttp3.MultipartBody
import okhttp3.RequestBody
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.Multipart
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Part
import retrofit2.http.Path

interface KayaApi {
    @POST("api/auth/whatsapp/start")
    suspend fun start(@Body body: StartRequest): StartResponse

    @POST("api/auth/whatsapp/status")
    suspend fun status(@Body body: StatusRequest): StatusResponse

    @GET("api/me")
    suspend fun me(): Me

    @GET("api/auth/sessions")
    suspend fun sessions(): List<DeviceSession>

    @DELETE("api/auth/sessions/{id}")
    suspend fun removeSession(@Path("id") id: String): Response<Unit>

    @POST("api/auth/logout")
    suspend fun logout(): Response<Unit>

    @GET("api/config")
    suspend fun config(): ServerConfig

    @GET("api/shops/{id}/state")
    suspend fun state(@Path("id") shopId: Long): ShopState

    @POST("api/shops/{id}/say")
    suspend fun say(@Path("id") shopId: Long, @Body body: SayRequest): SayResponse

    @Multipart
    @POST("api/shops/{id}/voice")
    suspend fun voice(
        @Path("id") shopId: Long,
        @Part audio: MultipartBody.Part,
        @Part("lang") lang: RequestBody,
    ): SayResponse

    @POST("api/push/token")
    suspend fun registerPush(@Body body: PushTokenRequest): Response<Unit>

    @DELETE("api/push/token")
    suspend fun unregisterPush(): Response<Unit>

    @POST("api/shops/{id}/lang")
    suspend fun setLang(@Path("id") shopId: Long, @Body body: LangRequest): Response<Unit>

    @PUT("api/shops/{id}/customers/{customerId}/phone")
    suspend fun setCustomerPhone(
        @Path("id") shopId: Long,
        @Path("customerId") customerId: Long,
        @Body body: PhoneRequest,
    ): PhoneResponse

    @DELETE("api/shops/{id}/customers/{customerId}/phone")
    suspend fun clearCustomerPhone(@Path("id") shopId: Long, @Path("customerId") customerId: Long): PhoneResponse

    @POST("api/shops/{id}/{kind}/{targetId}/phone/propose")
    suspend fun proposePhone(
        @Path("id") shopId: Long,
        @Path("kind") kind: String,
        @Path("targetId") targetId: Long,
        @Body body: ProposeRequest,
    ): SayResponse
}
