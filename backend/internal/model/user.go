// Package model はアプリケーション全体で共有するドメインの型とエラーを定義する。
package model

import (
	"errors"
	"time"
)

var (
	ErrNotFound   = errors.New("not found")
	ErrEmailTaken = errors.New("email already registered")
)

type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	DisplayName  string    `json:"displayName"`
	PasswordHash string    `json:"-"` // レスポンスに含めない
	CreatedAt    time.Time `json:"createdAt"`
}
