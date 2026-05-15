package errcode

import "testing"

func TestMsg(t *testing.T) {
	tests := []struct {
		name string
		code int
		want string
	}{
		{"成功", Success, "ok"},
		{"未知错误", Unknown, "unknown error"},
		{"参数无效", InvalidParam, "invalid parameter"},
		{"未授权", Unauthorized, "unauthorized"},
		{"Token过期", TokenExpired, "token expired"},
		{"禁止访问", Forbidden, "forbidden"},
		{"未找到", NotFound, "not found"},
		{"内部错误", InternalError, "internal server error"},
		{"用户不存在", UserNotFound, "user not found"},
		{"用户已存在", UserAlreadyExists, "user already exists"},
		{"密码错误", UserPasswordWrong, "username or password wrong"},
		{"消息不存在", MessageNotFound, "message not found"},
		{"消息发送失败", MessageSendFail, "message send failed"},
		{"未定义错误码", 99999, "unknown error"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Msg(tt.code); got != tt.want {
				t.Errorf("Msg(%d) = %q, want %q", tt.code, got, tt.want)
			}
		})
	}
}

func TestCodeConstants(t *testing.T) {
	// 验证错误码不重复
	codes := map[int32]bool{
		Success:             true,
		Unknown:             true,
		InvalidParam:        true,
		Unauthorized:        true,
		TokenExpired:        true,
		Forbidden:           true,
		NotFound:            true,
		InternalError:       true,
		UserNotFound:        true,
		UserAlreadyExists:   true,
		UserPasswordWrong:   true,
		MessageNotFound:     true,
		MessageSendFail:     true,
	}
	// 上面 14 个常量全部不同，验证 map 长度
	if len(codes) != 13 {
		t.Errorf("存在重复错误码，期望 13 个唯一码，实际 %d", len(codes))
	}
}
