package service

import (
	"context"
	"database/sql"
	"time"

	"github.com/novanexus/novanexus/internal/user/model"
	"github.com/novanexus/novanexus/internal/user/repo"
	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	repo *repo.UserRepo
}

func NewUserService(r *repo.UserRepo) *UserService {
	return &UserService{repo: r}
}

func (s *UserService) Register(ctx context.Context, username, password, nickname, email, phone string) (*model.User, error) {
	existing, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, model.ErrUserAlreadyExists
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: username,
		Password: string(hashed),
		Nickname: nickname,
		Email:    email,
		Phone:    phone,
	}
	id, err := s.repo.Create(ctx, user)
	if err != nil {
		return nil, err
	}
	user.ID = id
	return user, nil
}

func (s *UserService) Login(ctx context.Context, username, password string) (*model.User, error) {
	user, err := s.repo.FindByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, model.ErrUserNotFound
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, model.ErrPasswordWrong
	}
	return user, nil
}

func (s *UserService) GetUser(ctx context.Context, userID int64) (*model.User, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, model.ErrUserNotFound
	}
	return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, userID int64, nickname, avatar, email, phone *string, gender *int32) (*model.User, error) {
	user, err := s.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, model.ErrUserNotFound
	}

	if nickname != nil {
		user.Nickname = *nickname
	}
	if avatar != nil {
		user.Avatar = *avatar
	}
	if email != nil {
		user.Email = *email
	}
	if phone != nil {
		user.Phone = *phone
	}
	if gender != nil {
		user.Gender = *gender
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) BatchGetUserInfo(ctx context.Context, userIDs []int64) ([]*model.User, error) {
	users, err := s.repo.FindByIDs(ctx, userIDs)
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (s *UserService) SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	return s.repo.SaveRefreshToken(ctx, userID, token, expiresAt)
}

func (s *UserService) FindRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	rt, err := s.repo.FindRefreshToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if rt == nil {
		return nil, sql.ErrNoRows
	}
	return rt, nil
}

func (s *UserService) DeleteRefreshToken(ctx context.Context, token string) error {
	return s.repo.DeleteRefreshToken(ctx, token)
}
