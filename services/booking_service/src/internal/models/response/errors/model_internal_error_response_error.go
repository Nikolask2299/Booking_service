package errors

type InternalErrorResponseError struct {
	Code string `json:"code"`
	Message string `json:"message"`
}
