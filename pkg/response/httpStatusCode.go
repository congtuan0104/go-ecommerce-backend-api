package response

const (
	ErrCodeSuccess         = 2001
	ErrorCodeParamInvalid  = 2002 // Email invalid
	ErrorInvalidToken      = 3001
	ErrorCodeUserHasExists = 4001
)

var msg = map[int]string{
	ErrCodeSuccess:         "Success",
	ErrorCodeParamInvalid:  "Param Invalid",
	ErrorInvalidToken:      "Invalid Token",
	ErrorCodeUserHasExists: "User has exists",
}
