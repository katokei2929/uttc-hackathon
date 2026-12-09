package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
)

// fakeUsers はメモリ上の UserStore。
type fakeUsers struct {
	byID map[int64]*model.User
}

func newFakeUsers() *fakeUsers {
	return &fakeUsers{byID: map[int64]*model.User{}}
}

func (f *fakeUsers) Create(_ context.Context, u *model.User) error {
	for _, existing := range f.byID {
		if existing.Email == u.Email {
			return model.ErrEmailTaken
		}
	}
	u.ID = int64(len(f.byID) + 1)
	saved := *u
	f.byID[u.ID] = &saved
	return nil
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (*model.User, error) {
	for _, u := range f.byID {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, model.ErrNotFound
}

func (f *fakeUsers) FindByID(_ context.Context, id int64) (*model.User, error) {
	if u, ok := f.byID[id]; ok {
		return u, nil
	}
	return nil, model.ErrNotFound
}

func newTestService(t *testing.T) (*AuthService, *fakeUsers) {
	t.Helper()
	users := newFakeUsers()
	svc, err := NewAuthService(users, []byte(strings.Repeat("k", 32)), time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	return svc, users
}

func TestSignupThenAuthenticate(t *testing.T) {
	svc, users := newTestService(t)
	ctx := context.Background()

	user, token, err := svc.Signup(ctx, "  Taro@Example.com ", "password123", " 太郎 ")
	if err != nil {
		t.Fatalf("Signup: %v", err)
	}
	if user.Email != "taro@example.com" || user.DisplayName != "太郎" {
		t.Errorf("input was not normalized: email=%q displayName=%q", user.Email, user.DisplayName)
	}
	if stored := users.byID[user.ID].PasswordHash; stored == "" || stored == "password123" {
		t.Errorf("password must be stored hashed, got %q", stored)
	}

	got, err := svc.Authenticate(ctx, token)
	if err != nil {
		t.Fatalf("Authenticate: %v", err)
	}
	if got.ID != user.ID {
		t.Errorf("Authenticate returned user %d, want %d", got.ID, user.ID)
	}
}

func TestSignupValidation(t *testing.T) {
	svc, _ := newTestService(t)

	cases := []struct {
		name, email, password, displayName string
	}{
		{"invalid email", "not-an-email", "password123", "太郎"},
		{"email with display name", "Taro <taro@example.com>", "password123", "太郎"},
		{"short password", "taro@example.com", "short", "太郎"},
		{"password over bcrypt limit", "taro@example.com", strings.Repeat("a", 73), "太郎"},
		{"blank display name", "taro@example.com", "password123", "   "},
		{"long display name", "taro@example.com", "password123", strings.Repeat("あ", 51)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := svc.Signup(context.Background(), tc.email, tc.password, tc.displayName)
			var invalid *ValidationError
			if !errors.As(err, &invalid) {
				t.Errorf("got %v, want ValidationError", err)
			}
		})
	}
}

func TestSignupDuplicateEmail(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	if _, _, err := svc.Signup(ctx, "taro@example.com", "password123", "太郎"); err != nil {
		t.Fatal(err)
	}
	// 大文字小文字が違っても同じアドレスとして扱う
	_, _, err := svc.Signup(ctx, "TARO@example.com", "password456", "別の太郎")
	if !errors.Is(err, model.ErrEmailTaken) {
		t.Errorf("got %v, want ErrEmailTaken", err)
	}
}

func TestLogin(t *testing.T) {
	svc, _ := newTestService(t)
	ctx := context.Background()

	created, _, err := svc.Signup(ctx, "taro@example.com", "password123", "太郎")
	if err != nil {
		t.Fatal(err)
	}

	user, token, err := svc.Login(ctx, "Taro@example.com", "password123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if user.ID != created.ID || token == "" {
		t.Errorf("Login returned user %d, token %q", user.ID, token)
	}

	if _, _, err := svc.Login(ctx, "taro@example.com", "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("wrong password: got %v, want ErrInvalidCredentials", err)
	}
	if _, _, err := svc.Login(ctx, "nobody@example.com", "password123"); !errors.Is(err, ErrInvalidCredentials) {
		t.Errorf("unknown email: got %v, want ErrInvalidCredentials", err)
	}
}

func TestAuthenticateRejectsBadTokens(t *testing.T) {
	svc, users := newTestService(t)
	ctx := context.Background()

	user, token, err := svc.Signup(ctx, "taro@example.com", "password123", "太郎")
	if err != nil {
		t.Fatal(err)
	}

	t.Run("garbage", func(t *testing.T) {
		if _, err := svc.Authenticate(ctx, "not-a-token"); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("got %v, want ErrInvalidToken", err)
		}
	})

	t.Run("signed with another secret", func(t *testing.T) {
		other, err := NewAuthService(users, []byte(strings.Repeat("x", 32)), time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := other.Authenticate(ctx, token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("got %v, want ErrInvalidToken", err)
		}
	})

	t.Run("expired", func(t *testing.T) {
		svc.now = func() time.Time { return time.Now().Add(2 * time.Hour) }
		defer func() { svc.now = time.Now }()
		if _, err := svc.Authenticate(ctx, token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("got %v, want ErrInvalidToken", err)
		}
	})

	t.Run("user deleted", func(t *testing.T) {
		delete(users.byID, user.ID)
		if _, err := svc.Authenticate(ctx, token); !errors.Is(err, ErrInvalidToken) {
			t.Errorf("got %v, want ErrInvalidToken", err)
		}
	})
}

func TestNewAuthServiceRejectsShortSecret(t *testing.T) {
	if _, err := NewAuthService(newFakeUsers(), []byte("short"), time.Hour); err == nil {
		t.Error("expected an error for a short secret")
	}
}
