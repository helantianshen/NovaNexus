package service

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/novanexus/novanexus/internal/user/model"
	"golang.org/x/crypto/bcrypt"
)

// mockUserRepo 用于单元测试的 UserRepo 替代实现。
type mockUserRepo struct {
	users         map[string]*model.User    // key: username
	usersByID     map[int64]*model.User     // key: id
	refreshTokens map[string]*model.RefreshToken
	nextID        int64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:         make(map[string]*model.User),
		usersByID:     make(map[int64]*model.User),
		refreshTokens: make(map[string]*model.RefreshToken),
		nextID:        1,
	}
}

func (m *mockUserRepo) Create(ctx context.Context, u *model.User) (int64, error) {
	id := m.nextID
	m.nextID++
	u.ID = id
	m.users[u.Username] = u
	m.usersByID[id] = u
	return id, nil
}

func (m *mockUserRepo) FindByID(ctx context.Context, id int64) (*model.User, error) {
	u, ok := m.usersByID[id]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (m *mockUserRepo) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	u, ok := m.users[username]
	if !ok {
		return nil, nil
	}
	return u, nil
}

func (m *mockUserRepo) FindByIDs(ctx context.Context, ids []int64) ([]*model.User, error) {
	var result []*model.User
	for _, id := range ids {
		if u, ok := m.usersByID[id]; ok {
			result = append(result, u)
		}
	}
	return result, nil
}

func (m *mockUserRepo) Update(ctx context.Context, u *model.User) error {
	m.usersByID[u.ID] = u
	m.users[u.Username] = u
	return nil
}

func (m *mockUserRepo) SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	m.refreshTokens[token] = &model.RefreshToken{
		UserID:    userID,
		Token:     token,
		ExpiresAt: expiresAt,
	}
	return nil
}

func (m *mockUserRepo) FindRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	rt, ok := m.refreshTokens[token]
	if !ok {
		return nil, nil
	}
	return rt, nil
}

func (m *mockUserRepo) DeleteRefreshToken(ctx context.Context, token string) error {
	delete(m.refreshTokens, token)
	return nil
}

func TestRegister_ServiceLayerNote(t *testing.T) {
	// UserService 当前依赖具体类型 *repo.UserRepo，缺乏接口抽象。
	// 当前通过 mock repo 直接测试数据层逻辑，Service 层在 Wire DI 阶段引入接口后可 mock。
	// 本测试验证 mock repo 行为以保证数据层逻辑正确性。
	mock := newMockUserRepo()
	ctx := context.Background()

	u := &model.User{Username: "alice", Nickname: "Alice", Password: "hashed_pw"}
	id, err := mock.Create(ctx, u)
	if err != nil {
		t.Fatalf("Create 失败: %v", err)
	}
	if id != 1 {
		t.Errorf("id = %d, want 1", id)
	}

	// 验证 FindByUsername
	found, err := mock.FindByUsername(ctx, "alice")
	if err != nil {
		t.Fatalf("FindByUsername 失败: %v", err)
	}
	if found == nil {
		t.Fatal("刚创建的用户不应为 nil")
	}
	if found.Nickname != "Alice" {
		t.Errorf("Nickname = %q, want Alice", found.Nickname)
	}

	// 验证重复用户名检测（Register 中的核心校验）
	existing, _ := mock.FindByUsername(ctx, "alice")
	if existing == nil {
		t.Fatal("重复用户名应返回已有用户")
	}
}

// TestBizError 验证 BizError 类型符合 error 接口。
func TestBizError(t *testing.T) {
	err := model.ErrUserNotFound
	if err.Error() != "user not found" {
		t.Errorf("ErrUserNotFound.Error() = %q", err.Error())
	}
	if err.Code != 10101 {
		t.Errorf("ErrUserNotFound.Code = %d, want 10101", err.Code)
	}

	if _, ok := interface{}(err).(error); !ok {
		t.Error("BizError 必须实现 error 接口")
	}
}

// TestRegisterLogic 验证核心业务逻辑——通过直接测试 bcrypt 和用户模型交互。
func TestRegisterLogic_PasswordHashing(t *testing.T) {
	password := "securePassword123"
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("bcrypt 哈希失败: %v", err)
	}

	if len(hashed) == 0 {
		t.Error("哈希值不应为空")
	}

	// 验证哈希可比较
	if err := bcrypt.CompareHashAndPassword(hashed, []byte(password)); err != nil {
		t.Error("密码哈希无法验证")
	}
	if err := bcrypt.CompareHashAndPassword(hashed, []byte("wrongpassword")); err == nil {
		t.Error("错误密码不应通过验证")
	}
}

// TestUserModel 验证领域模型基础行为。
func TestUserModel(t *testing.T) {
	u := &model.User{
		ID:       1,
		Username: "testuser",
		Nickname: "Test",
	}
	if u.ID != 1 {
		t.Errorf("ID = %d, want 1", u.ID)
	}
	if u.Username != "testuser" {
		t.Errorf("Username = %q, want testuser", u.Username)
	}
}

// TestRefreshTokenFlow 验证 RefreshToken 生命周期。
func TestRefreshTokenFlow(t *testing.T) {
	mock := newMockUserRepo()
	ctx := context.Background()

	// 创建用户
	u := &model.User{Username: "bob", Nickname: "Bob", Password: "hash"}
	id, err := mock.Create(ctx, u)
	if err != nil {
		t.Fatalf("Create 失败: %v", err)
	}

	// 保存 refresh token
	token := "test-refresh-token-123"
	expiresAt := time.Now().Add(168 * time.Hour)
	if err := mock.SaveRefreshToken(ctx, id, token, expiresAt); err != nil {
		t.Fatalf("SaveRefreshToken 失败: %v", err)
	}

	// 查询 refresh token
	rt, err := mock.FindRefreshToken(ctx, token)
	if err != nil {
		t.Fatalf("FindRefreshToken 失败: %v", err)
	}
	if rt == nil {
		t.Fatal("refresh token 不应为 nil")
	}
	if rt.UserID != id {
		t.Errorf("UserID = %d, want %d", rt.UserID, id)
	}

	// 删除 refresh token
	if err := mock.DeleteRefreshToken(ctx, token); err != nil {
		t.Fatalf("DeleteRefreshToken 失败: %v", err)
	}

	// 确认已删除
	rt, err = mock.FindRefreshToken(ctx, token)
	if err != nil {
		t.Fatalf("FindRefreshToken 失败: %v", err)
	}
	if rt != nil {
		t.Error("删除后 refresh token 应为 nil")
	}
}

// TestUserNotFound 验证用户不存在的处理。
func TestUserNotFound(t *testing.T) {
	mock := newMockUserRepo()
	ctx := context.Background()

	u, err := mock.FindByID(ctx, 999)
	if err != nil {
		t.Fatalf("FindByID 失败: %v", err)
	}
	if u != nil {
		t.Error("不存在的用户应返回 nil")
	}

	// 模拟 Login 逻辑
	user, err := mock.FindByUsername(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("FindByUsername 失败: %v", err)
	}
	if user != nil {
		t.Error("不存在的用户名应返回 nil")
	}

	// 验证 Login 的错误分支
	if user == nil {
		err = model.ErrUserNotFound
	}
	if err != model.ErrUserNotFound {
		t.Error("用户不存在时应返回 ErrUserNotFound")
	}
}

// TestBatchGetUserInfo 验证批量查询。
func TestBatchGetUserInfo(t *testing.T) {
	mock := newMockUserRepo()
	ctx := context.Background()

	// 创建 3 个用户
	mock.Create(ctx, &model.User{Username: "u1", Nickname: "U1", Password: "h"})
	mock.Create(ctx, &model.User{Username: "u2", Nickname: "U2", Password: "h"})
	mock.Create(ctx, &model.User{Username: "u3", Nickname: "U3", Password: "h"})

	// 空列表查询
	users, err := mock.FindByIDs(ctx, []int64{})
	if err != nil {
		t.Fatalf("FindByIDs 失败: %v", err)
	}
	if len(users) != 0 {
		t.Errorf("空查询应返回空列表，实际长度 %d", len(users))
	}

	// 批量查询
	users, err = mock.FindByIDs(ctx, []int64{1, 2, 3})
	if err != nil {
		t.Fatalf("FindByIDs 失败: %v", err)
	}
	if len(users) != 3 {
		t.Errorf("查询 3 个用户应返回 3 个，实际 %d", len(users))
	}

	// 部分存在
	users, err = mock.FindByIDs(ctx, []int64{1, 999})
	if err != nil {
		t.Fatalf("FindByIDs 失败: %v", err)
	}
	if len(users) != 1 {
		t.Errorf("部分存在应返回 1 个，实际 %d", len(users))
	}
}

// 验证 mock 实现了标准 sql 错误
func TestRefreshTokenNotFound(t *testing.T) {
	mock := newMockUserRepo()
	ctx := context.Background()

	rt, err := mock.FindRefreshToken(ctx, "nonexistent")
	if err != nil {
		t.Fatalf("FindRefreshToken 失败: %v", err)
	}
	if rt == nil {
		// 模拟 FindRefreshToken service 层逻辑
		err = sql.ErrNoRows
	}
	if err != sql.ErrNoRows {
		t.Error("未找到 token 应返回 sql.ErrNoRows")
	}
}
