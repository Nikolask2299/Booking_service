# {{classname}}

All URIs are relative to *http://localhost:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**RoomsCreatePost**](RoomsApi.md#RoomsCreatePost) | **Post** /rooms/create | Создать переговорку (только admin)
[**RoomsListGet**](RoomsApi.md#RoomsListGet) | **Get** /rooms/list | Список переговорок (admin и user)

# **RoomsCreatePost**
> InlineResponse2011 RoomsCreatePost(ctx, body)
Создать переговорку (только admin)

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**RoomsCreateBody**](RoomsCreateBody.md)|  | 

### Return type

[**InlineResponse2011**](inline_response_201_1.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RoomsListGet**
> InlineResponse200 RoomsListGet(ctx, )
Список переговорок (admin и user)

### Required Parameters
This endpoint does not need any parameter.

### Return type

[**InlineResponse200**](inline_response_200.md)

### Authorization

[BearerAuth](../README.md#BearerAuth)

### HTTP request headers

 - **Content-Type**: Not defined
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

