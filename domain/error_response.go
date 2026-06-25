package domain

type APIResponse struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func SuccessResponse(data interface{}) APIResponse {
	return APIResponse{
		Code:    "00",
		Message: "success",
		Data:    data,
	}
}

func ErrorResponse(code string, message string) APIResponse {
	return APIResponse{
		Code:    code,
		Message: message,
		Data:    struct{}{},
	}
}
