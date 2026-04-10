# {{classname}}

All URIs are relative to *http://localhost:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**RoomsRoomIdSlotsListGet**](SlotsApi.md#RoomsRoomIdSlotsListGet) | **Get** /rooms/{roomId}/slots/list | Список доступных для бронирования слотов по переговорке и дате (admin и user). Наиболее нагруженный эндпоинт.

# **RoomsRoomIdSlotsListGet**
> InlineResponse2001 RoomsRoomIdSlotsListGet(ctx, roomId, date)
Список доступных для бронирования слотов по переговорке и дате (admin и user). Наиболее нагруженный эндпоинт.

Возвращает слоты, не занятые активной бронью, для указанной переговорки на указанную дату. Все даты и время передаются и возвращаются в UTC. Параметр `date` является обязательным; при его отсутствии возвращается 400. Если у переговорки нет расписания — возвращается пустой список (переговорка считается всегда недоступной). 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **roomId** | [**string**](.md)| Идентификатор переговорки | 
  **date** | **string**| Дата в формате ISO 8601 (например: 2024-06-10). Обязательный параметр; при отсутствии — 400. | 

### Return type

[**InlineResponse2001**](inline_response_200_1.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

