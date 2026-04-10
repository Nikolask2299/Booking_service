# {{classname}}

All URIs are relative to *http://localhost:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**BookingsBookingIdCancelPost**](BookingsApi.md#BookingsBookingIdCancelPost) | **Post** /bookings/{bookingId}/cancel | Отменить бронь (только своя бронь, только user)
[**BookingsCreatePost**](BookingsApi.md#BookingsCreatePost) | **Post** /bookings/create | Создать бронь на слот (только user). Опционально — запросить ссылку на конференцию.
[**BookingsListGet**](BookingsApi.md#BookingsListGet) | **Get** /bookings/list | Список всех броней с пагинацией (только admin)
[**BookingsMyGet**](BookingsApi.md#BookingsMyGet) | **Get** /bookings/my | Список броней текущего пользователя (только user)

# **BookingsBookingIdCancelPost**
> InlineResponse2013 BookingsBookingIdCancelPost(ctx, bookingId)
Отменить бронь (только своя бронь, только user)

Доступно только роли user. Пользователь может отменить только свою бронь. Операция **идемпотентна**: повторный вызов на уже отменённой брони не является ошибкой и возвращает 200 с актуальным состоянием брони (status: cancelled). При попытке отменить чужую бронь — 403. При отсутствии брони с указанным ID — 404. 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **bookingId** | [**string**](.md)| Идентификатор брони | 

### Return type

[**InlineResponse2013**](inline_response_201_3.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **BookingsCreatePost**
> InlineResponse2013 BookingsCreatePost(ctx, body)
Создать бронь на слот (только user). Опционально — запросить ссылку на конференцию.

Доступно только роли user. Администратор не может создавать брони (403). `userId` берётся из JWT-токена, а не из тела запроса. Если временной слот находится в прошлом (start < now), возвращается 400 (INVALID_REQUEST). 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**BookingsCreateBody**](BookingsCreateBody.md)|  | 

### Return type

[**InlineResponse2013**](inline_response_201_3.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **BookingsListGet**
> InlineResponse2002 BookingsListGet(ctx, optional)
Список всех броней с пагинацией (только admin)

Доступно только роли admin. Поддерживает пагинацию через параметры `page` и `pageSize`. Оба параметра опциональны; значения по умолчанию: `page=1`, `pageSize=20`. Максимальное значение `pageSize` — 100. 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
 **optional** | ***BookingsApiBookingsListGetOpts** | optional parameters | nil if no parameters

### Optional Parameters
Optional parameters are passed through a pointer to a BookingsApiBookingsListGetOpts struct
Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **page** | **optional.Int32**| Номер страницы (начиная с 1). По умолчанию 1. | [default to 1]
 **pageSize** | **optional.Int32**| Количество записей на странице. По умолчанию 20, максимум 100. | [default to 20]

### Return type

[**InlineResponse2002**](inline_response_200_2.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **BookingsMyGet**
> InlineResponse2003 BookingsMyGet(ctx, )
Список броней текущего пользователя (только user)

Доступно только роли user. Возвращает брони пользователя, чей `user_id` содержится в JWT-токене. Возвращаются только брони на будущие слоты (start >= now); брони на уже прошедшие слоты в ответ не включаются. 

### Required Parameters
This endpoint does not need any parameter.

### Return type

[**InlineResponse2003**](inline_response_200_3.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

