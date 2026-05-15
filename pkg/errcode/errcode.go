package errcode

// 统一业务错误码
const (
	Success       = 0
	Unknown       = 10000
	InvalidParam  = 10001
	Unauthorized  = 10002
	TokenExpired  = 10003
	Forbidden     = 10004
	NotFound      = 10005
	InternalError = 10006

	// 用户相关 101xx
	UserNotFound      = 10101
	UserAlreadyExists = 10102
	UserPasswordWrong = 10103

	// 消息相关 102xx
	MessageNotFound = 10201
	MessageSendFail = 10202
)

var msgMap = map[int]string{
	Success:       "ok",
	Unknown:       "unknown error",
	InvalidParam:  "invalid parameter",
	Unauthorized:  "unauthorized",
	TokenExpired:  "token expired",
	Forbidden:     "forbidden",
	NotFound:      "not found",
	InternalError: "internal server error",

	UserNotFound:      "user not found",
	UserAlreadyExists: "user already exists",
	UserPasswordWrong: "username or password wrong",

	MessageNotFound: "message not found",
	MessageSendFail: "message send failed",
}

func Msg(code int) string {
	if m, ok := msgMap[code]; ok {
		return m
	}
	return "unknown error"
}
