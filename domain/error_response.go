package domain

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func NewErrorResponse(errorType, message string) *ErrorResponse {
	return &ErrorResponse{
		Error:   errorType,
		Message: message,
	}
}