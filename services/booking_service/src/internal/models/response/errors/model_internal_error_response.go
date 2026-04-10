package errors

type InternalErrorResponse struct {
	Error_ *InternalErrorResponseError `json:"error"`
}
