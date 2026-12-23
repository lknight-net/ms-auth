package response

const (
	ErrorTokenNotFound                       = "102"
	ErrorTokenInvalid                        = "103"
	ErrorUserNotFound                        = "104"
	ErrorUsernameAlreadyExist                = "105"
	ErrorEmailAlreadyExist                   = "106"
	ErrorIncorrectDataWhenAttemptingToDecode = "107"
	ErrorValidation                          = "108"
	ErrorUnknown                             = "109"
)

type ErrorResponse struct {
	Success     bool   `json:"success"`
	Description string `json:"description"`
	CodeError   string `json:"code"`
}

func NewErrorResponse(description, code string) *ErrorResponse {
	return &ErrorResponse{
		Success:     false,
		Description: description,
		CodeError:   code,
	}
}
