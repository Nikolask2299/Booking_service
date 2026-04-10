package errors

type ErrorResponse struct {
	Error_ *ErrorResponseError `json:"error"`
}
