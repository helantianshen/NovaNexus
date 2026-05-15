package repo

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/novanexus/novanexus/internal/user/model"
)

type UserRepo struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(ctx context.Context, u *model.User) (int64, error) {
	query := `INSERT INTO users (username, password, nickname, email, phone, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`
	result, err := r.db.ExecContext(ctx, query,
		u.Username, u.Password, u.Nickname, u.Email, u.Phone, time.Now(), time.Now())
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (r *UserRepo) FindByID(ctx context.Context, id int64) (*model.User, error) {
	var u model.User
	query := `SELECT id, username, password, nickname, avatar, email, phone, gender, status, created_at, updated_at
		FROM users WHERE id = ? AND status = 1`
	err := r.db.GetContext(ctx, &u, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func (r *UserRepo) FindByUsername(ctx context.Context, username string) (*model.User, error) {
	var u model.User
	query := `SELECT id, username, password, nickname, avatar, email, phone, gender, status, created_at, updated_at
		FROM users WHERE username = ?`
	err := r.db.GetContext(ctx, &u, query, username)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &u, err
}

func (r *UserRepo) Update(ctx context.Context, u *model.User) error {
	query := `UPDATE users SET nickname = ?, avatar = ?, email = ?, phone = ?, gender = ?, updated_at = ?
		WHERE id = ? AND status = 1`
	_, err := r.db.ExecContext(ctx, query,
		u.Nickname, u.Avatar, u.Email, u.Phone, u.Gender, time.Now(), u.ID)
	return err
}

func (r *UserRepo) SaveRefreshToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	query := `INSERT INTO refresh_tokens (user_id, token, expires_at, created_at) VALUES (?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query, userID, token, expiresAt, time.Now())
	return err
}

func (r *UserRepo) FindRefreshToken(ctx context.Context, token string) (*model.RefreshToken, error) {
	var rt model.RefreshToken
	query := `SELECT id, user_id, token, expires_at, created_at FROM refresh_tokens WHERE token = ?`
	err := r.db.GetContext(ctx, &rt, query, token)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &rt, err
}

func (r *UserRepo) FindByIDs(ctx context.Context, ids []int64) ([]*model.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	query, args, err := sqlx.In(`SELECT id, username, password, nickname, avatar, email, phone, gender, status, created_at, updated_at
		FROM users WHERE id IN (?) AND status = 1`, ids)
	if err != nil {
		return nil, err
	}
	var users []*model.User
	if err := r.db.SelectContext(ctx, &users, query, args...); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *UserRepo) DeleteRefreshToken(ctx context.Context, token string) error {
	query := `DELETE FROM refresh_tokens WHERE token = ?`
	_, err := r.db.ExecContext(ctx, query, token)
	return err
}
