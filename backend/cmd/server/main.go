package main

import (
	"context"
	"crypto/rand"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/keigo/uttc-hackathon/backend/internal/db"
	"github.com/keigo/uttc-hackathon/backend/internal/handler"
	"github.com/keigo/uttc-hackathon/backend/internal/repository"
	"github.com/keigo/uttc-hackathon/backend/internal/service"
	"github.com/keigo/uttc-hackathon/backend/migrations"
)

const tokenTTL = 7 * 24 * time.Hour

func main() {
	conn, err := db.Open()
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer conn.Close()

	migrateCtx, cancelMigrate := context.WithTimeout(context.Background(), time.Minute)
	err = db.Migrate(migrateCtx, conn, migrations.FS)
	cancelMigrate()
	if err != nil {
		log.Fatalf("migrate: %v", err)
	}

	auth, err := service.NewAuthService(repository.NewUserRepository(conn), jwtSecret(), tokenTTL)
	if err != nil {
		log.Fatalf("auth: %v", err)
	}

	mux := http.NewServeMux()
	itemRepo := repository.NewItemRepository(conn)
	items := service.NewItemService(itemRepo)
	conversations := service.NewConversationService(repository.NewConversationRepository(conn), itemRepo)
	handler.New(conn, auth, items, conversations).Register(mux)

	origins := strings.Split(getenv("ALLOWED_ORIGINS", "http://localhost:5173"), ",")
	srv := &http.Server{
		Addr:              ":" + getenv("PORT", "8080"),
		Handler:           handler.CORS(origins, mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server: %v", err)
		}
	}()

	// Cloud Run は停止時に SIGTERM を送るので、処理中のリクエストを待ってから終了する
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}

// jwtSecret は JWT_SECRET を返す。
//
// ローカルで未設定のときは起動ごとにランダムな値を作る(再起動でログインが切れる)。
// Cloud Run ではインスタンスごとに値が変わるとログインが通らなくなるため、未設定なら起動しない。
func jwtSecret() []byte {
	if v := os.Getenv("JWT_SECRET"); v != "" {
		return []byte(v)
	}
	if os.Getenv("K_SERVICE") != "" {
		log.Fatal("JWT_SECRET is required on Cloud Run")
	}
	log.Print("JWT_SECRET is not set; using a random secret for this process")
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		log.Fatalf("generate secret: %v", err)
	}
	return secret
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
