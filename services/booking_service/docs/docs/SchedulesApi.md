# {{classname}}

All URIs are relative to *http://localhost:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**RoomsRoomIdScheduleCreatePost**](SchedulesApi.md#RoomsRoomIdScheduleCreatePost) | **Post** /rooms/{roomId}/schedule/create | Создать расписание переговорки (только admin, только один раз). Длительность слота 30 мин. После создания расписание изменить нельзя.

# **RoomsRoomIdScheduleCreatePost**
> InlineResponse2012 RoomsRoomIdScheduleCreatePost(ctx, body, roomId)
Создать расписание переговорки (только admin, только один раз). Длительность слота 30 мин. После создания расписание изменить нельзя.

Доступно только роли admin. Расписание можно создать только один раз для каждой переговорки. Поле `daysOfWeek` должно содержать значения от 1 до 7 (1=Пн, 7=Вс). При передаче значений вне этого диапазона возвращается 400. 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**Schedule**](Schedule.md)|  | 
  **roomId** | [**string**](.md)| Идентификатор переговорки | 

### Return type

[**InlineResponse2012**](inline_response_201_2.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

