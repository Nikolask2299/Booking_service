# {{classname}}

All URIs are relative to *http://localhost:8080*

Method | HTTP request | Description
------------- | ------------- | -------------
[**DummyLoginPost**](AuthApi.md#DummyLoginPost) | **Post** /dummyLogin | Получить тестовый JWT по роли (ОБЯЗАТЕЛЬНО). Доступен без авторизации.
[**LoginPost**](AuthApi.md#LoginPost) | **Post** /login | Авторизация по email и паролю (ДОПОЛНИТЕЛЬНОЕ ЗАДАНИЕ — необязательно)
[**RegisterPost**](AuthApi.md#RegisterPost) | **Post** /register | Регистрация пользователя (ДОПОЛНИТЕЛЬНОЕ ЗАДАНИЕ — необязательно)

# **DummyLoginPost**
> Token DummyLoginPost(ctx, body)
Получить тестовый JWT по роли (ОБЯЗАТЕЛЬНО). Доступен без авторизации.

Выдаёт тестовый JWT для указанной роли (admin / user). Для каждой роли возвращается **фиксированный UUID** пользователя: один и тот же UUID для всех запросов с ролью admin и один и тот же UUID для роли user. Это обеспечивает стабильность при тестировании сценариев, требующих проверки владельца брони. JWT должен содержать как минимум `user_id` (UUID) и `role`. Этот эндпоинт является **обязательным** и должен быть реализован в любом случае, независимо от реализации `/register` и `/login`. Принимает только допустимые значения роли: `admin` или `user`; иные значения — 400. 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**DummyLoginBody**](DummyLoginBody.md)|  | 

### Return type

[**Token**](Token.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **LoginPost**
> Token LoginPost(ctx, body)
Авторизация по email и паролю (ДОПОЛНИТЕЛЬНОЕ ЗАДАНИЕ — необязательно)

Авторизует пользователя по email и паролю, возвращает JWT. Реализация этого эндпоинта является **дополнительным заданием**. Для авторизации в рамках обязательной части используйте `/dummyLogin`. Доступен без авторизации. 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**LoginBody**](LoginBody.md)|  | 

### Return type

[**Token**](Token.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

# **RegisterPost**
> InlineResponse201 RegisterPost(ctx, body)
Регистрация пользователя (ДОПОЛНИТЕЛЬНОЕ ЗАДАНИЕ — необязательно)

Создаёт нового пользователя и возвращает его данные. Реализация этого эндпоинта является **дополнительным заданием**. Для авторизации в рамках обязательной части используйте `/dummyLogin`. Доступен без авторизации. 

### Required Parameters

Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **ctx** | **context.Context** | context for authentication, logging, cancellation, deadlines, tracing, etc.
  **body** | [**RegisterBody**](RegisterBody.md)|  | 

### Return type

[**InlineResponse201**](inline_response_201.md)

### Authorization

No authorization required

### HTTP request headers

 - **Content-Type**: application/json
 - **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to Model list]](../README.md#documentation-for-models) [[Back to README]](../README.md)

