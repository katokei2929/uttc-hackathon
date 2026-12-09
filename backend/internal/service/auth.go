// Package service はユースケース(業務ロジック)を実装する。
package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
)

const (
	minPasswordLen = 8
	maxPasswordLen = 72 // bcrypt が扱える上限(バイト)
	maxDisplayName = 50
	maxEmailLen    = 255
)

var (
	// ErrInvalidCredentials はメールアドレスかパスワードが違うことを表す。
	// どちらが違うかは攻撃者の手がかりになるので区別しない。
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
)

// ValidationError は入力内容の誤りを表す。Message は利用者にそのまま見せてよい。
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

// UserStore は AuthService が必要とする永続化の操作。
type UserStore interface {
	Create(ctx context.Context, u *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id int64) (*model.User, error)
}

type AuthService struct {
	users     UserStore
	secret    []byte
	tokenTTL  time.Duration
	now       func() time.Time
	dummyHash []byte
}

func NewAuthService(users UserStore, secret []byte, tokenTTL time.Duration) (*AuthService, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT secret must be at least 32 bytes")
	}
	// 未登録のメールアドレスでも登録済みの場合と同じ時間をかけるための比較対象
	dummy, err := bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	return &AuthService{users: users, secret: secret, tokenTTL: tokenTTL, now: time.Now, dummyHash: dummy}, nil
}

// Signup は利用者を登録し、ログイン済みのトークンを返す。
func (s *AuthService) Signup(ctx context.Context, email, password, displayName string) (*model.User, string, error) {
	email = normalizeEmail(email)
	displayName = strings.TrimSpace(displayName)

	if err := validateSignup(email, password, displayName); err != nil {
		return nil, "", err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", fmt.Errorf("hash password: %w", err)
	}

	u := &model.User{Email: email, PasswordHash: string(hash), DisplayName: displayName}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, "", err
	}

	token, err := s.issueToken(u.ID)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

// Login はメールアドレスとパスワードを確かめ、トークンを返す。
func (s *AuthService) Login(ctx context.Context, email, password string) (*model.User, string, error) {
	u, err := s.users.FindByEmail(ctx, normalizeEmail(email))
	if errors.Is(err, model.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(s.dummyHash, []byte(password))
		return nil, "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	token, err := s.issueToken(u.ID)
	if err != nil {
		return nil, "", err
	}
	return u, token, nil
}

// Authenticate はトークンを検証し、その持ち主を返す。
func (s *AuthService) Authenticate(ctx context.Context, token string) (*model.User, error) {
	claims := &jwt.RegisteredClaims{}
	_, err := jwt.ParseWithClaims(token, claims,
		func(*jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
		jwt.WithTimeFunc(s.now),
	)
	if err != nil {
		return nil, ErrInvalidToken
	}

	id, err := strconv.ParseInt(claims.Subject, 10, 64)
	if err != nil {
		return nil, ErrInvalidToken
	}

	u, err := s.users.FindByID(ctx, id)
	if errors.Is(err, model.ErrNotFound) {
		return nil, ErrInvalidToken
	}
	return u, err
}

func (s *AuthService) issueToken(userID int64) (string, error) {
	now := s.now()
	claims := jwt.RegisteredClaims{
		Subject:   strconv.FormatInt(userID, 10),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func validateSignup(email, password, displayName string) error {
	addr, err := mail.ParseAddress(email)
	// ParseAddress は "名前 <a@b>" 形式も受け付けるので、アドレスだけの入力に限る
	if err != nil || addr.Address != email || len(email) > maxEmailLen {
		return &ValidationError{Message: "メールアドレスの形式が正しくありません"}
	}
	if len(password) < minPasswordLen {
		return &ValidationError{Message: fmt.Sprintf("パスワードは%d文字以上にしてください", minPasswordLen)}
	}
	if len(password) > maxPasswordLen {
		return &ValidationError{Message: fmt.Sprintf("パスワードは%dバイト以内にしてください", maxPasswordLen)}
	}
	if displayName == "" {
		return &ValidationError{Message: "表示名を入力してください"}
	}
	if utf8.RuneCountInString(displayName) > maxDisplayName {
		return &ValidationError{Message: fmt.Sprintf("表示名は%d文字以内にしてください", maxDisplayName)}
	}
	return nil
}
