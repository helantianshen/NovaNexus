package model

import "time"

// User represents a user entity in the database.
type User struct {
	ID        int64     `db:"id"`
	Username  string    `db:"username"`
	Password  string    `db:"password"`
	Nickname  string    `db:"nickname"`
	Avatar    string    `db:"avatar"`
	Email     string    `db:"email"`
	Phone     string    `db:"phone"`
	Gender    int32     `db:"gender"`
	Status    int32     `db:"status"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

// RefreshToken represents a refresh token stored in DB.
type RefreshToken struct {
	ID        int64     `db:"id"`
	UserID    int64     `db:"user_id"`
	Token     string    `db:"token"`
	ExpiresAt time.Time `db:"expires_at"`
	CreatedAt time.Time `db:"created_at"`
}

// BizError is a domain-level business error with an error code.
// Handler layers use type assertion to distinguish business errors from system errors.
type BizError struct {
	Code int32
	Msg  string
}

func (e *BizError) Error() string { return e.Msg }

// Predefined domain errors.
var (
	ErrUserAlreadyExists = &BizError{Code: 10102, Msg: "user already exists"}
	ErrUserNotFound      = &BizError{Code: 10101, Msg: "user not found"}
	ErrPasswordWrong     = &BizError{Code: 10103, Msg: "username or password wrong"}
)
