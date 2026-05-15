package auth

import (
	"testing"
	"time"
)

func TestGenerateAndParseAccessToken(t *testing.T) {
	tm := NewTokenManager("test-secret-key", 2*time.Hour, 168*time.Hour)

	token, err := tm.GenerateAccessToken(42, "alice")
	if err != nil {
		t.Fatalf("GenerateAccessToken 失败: %v", err)
	}
	if token == "" {
		t.Fatal("token 为空")
	}

	claims, err := tm.ParseToken(token)
	if err != nil {
		t.Fatalf("ParseToken 失败: %v", err)
	}
	if claims.UserID != 42 {
		t.Errorf("UserID = %d, want 42", claims.UserID)
	}
	if claims.Username != "alice" {
		t.Errorf("Username = %q, want %q", claims.Username, "alice")
	}
}

func TestParseInvalidToken(t *testing.T) {
	tm := NewTokenManager("secret", 1*time.Hour, 1*time.Hour)

	_, err := tm.ParseToken("not.a.valid.token")
	if err == nil {
		t.Error("无效 token 应返回错误")
	}
}

func TestParseToken_WrongSecret(t *testing.T) {
	tmA := NewTokenManager("secret-a", 1*time.Hour, 1*time.Hour)
	tmB := NewTokenManager("secret-b", 1*time.Hour, 1*time.Hour)

	token, err := tmA.GenerateAccessToken(1, "test")
	if err != nil {
		t.Fatalf("生成 token 失败: %v", err)
	}

	_, err = tmB.ParseToken(token)
	if err == nil {
		t.Error("不同密钥的 token 应解析失败")
	}
}

func TestGenerateRefreshToken(t *testing.T) {
	tm := NewTokenManager("secret", 1*time.Hour, 1*time.Hour)

	t1, err := tm.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken 失败: %v", err)
	}
	t2, err := tm.GenerateRefreshToken()
	if err != nil {
		t.Fatalf("GenerateRefreshToken 失败: %v", err)
	}
	if t1 == t2 {
		t.Error("两次生成的 refresh token 不应相同")
	}
	// refresh token 是 hex 编码的 32 字节随机数 = 64 个 hex 字符
	if len(t1) != 64 {
		t.Errorf("refresh token 长度 = %d, want 64", len(t1))
	}
}

func TestTokenExpireAccess(t *testing.T) {
	tm := NewTokenManager("secret", -1*time.Second, 1*time.Hour)

	token, err := tm.GenerateAccessToken(1, "test")
	if err != nil {
		t.Fatalf("生成 token 失败: %v", err)
	}

	_, err = tm.ParseToken(token)
	if err == nil {
		t.Error("过期 token 应返回错误")
	}
}

func TestTokenManager_Accessors(t *testing.T) {
	tm := NewTokenManager("s", 2*time.Hour, 7*24*time.Hour)
	if tm.AccessExpire() != 2*time.Hour {
		t.Errorf("AccessExpire = %v, want 2h", tm.AccessExpire())
	}
	if tm.RefreshExpire() != 168*time.Hour {
		t.Errorf("RefreshExpire = %v, want 168h", tm.RefreshExpire())
	}
}
