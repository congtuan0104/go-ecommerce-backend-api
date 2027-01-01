package response

type Code int

const (
	CodeSuccess        Code = 10000
	CodeBadRequest     Code = 10001
	CodeValidation     Code = 10002
	CodeUnauthorized   Code = 10003
	CodeForbidden      Code = 10004
	CodeNotFound       Code = 10005
	CodeConflict       Code = 10006
	CodeInternalError  Code = 10007
	CodeNotImplemented Code = 10008
)

var messages = map[Code]string{
	CodeSuccess:        "Success",
	CodeBadRequest:     "Bad request",
	CodeValidation:     "Validation failed",
	CodeUnauthorized:   "Unauthorized",
	CodeForbidden:      "Forbidden",
	CodeNotFound:       "Resource not found",
	CodeConflict:       "Conflict",
	CodeInternalError:  "Internal server error",
	CodeNotImplemented: "Not implemented",
}

func GetMessage(code Code) string {
	if msg, exists := messages[code]; exists {
		return msg
	}
	return ""
}
