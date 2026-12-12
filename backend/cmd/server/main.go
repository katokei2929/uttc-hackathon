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
	"github.com/keigo/uttc-hackathon/backend/internal/gemini"
	"github.com/keigo/uttc-hackathon/backend/internal/handler"
	"github.com/keigo/uttc-hackathon/backend/internal/repository"
	"github.com/keigo/uttc-hackathon/backend/internal/seed"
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
	convRepo := repository.NewConversationRepository(conn)
	conversations := service.NewConversationService(convRepo, itemRepo)

	// SEED_DEMO_PASSWORD があれば、そのパスワードでデモ用のアカウントと商品を一度だけ投入する
	if password := os.Getenv("SEED_DEMO_PASSWORD"); password != "" {
		seedCtx, cancelSeed := context.WithTimeout(context.Background(), time.Minute)
		err := seed.Run(seedCtx, password, auth, itemRepo, convRepo)
		cancelSeed()
		if err != nil {
			// デモデータの失敗でサービス全体を止めない
			log.Printf("%v", err)
		}
	}

	ai := service.NewAIService(newGenerator(), conversations)
	items := service.NewItemService(itemRepo, ai)
	handler.New(conn, auth, items, conversations, ai).Register(mux)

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

// newGenerator は生成 AI のクライアントを返す。使えないときは nil(AI 機能は無効になる)。
//
// GOOGLE_CLOUD_PROJECT があれば Vertex AI 経由の Gemini を使う。
// AI_BACKEND=fake なら、ローカルで画面を確かめるための固定応答を使う。
func newGenerator() service.Generator {
	if os.Getenv("AI_BACKEND") == "fake" {
		log.Print("ai: using the fake generator")
		return gemini.Fake{}
	}
	project := os.Getenv("GOOGLE_CLOUD_PROJECT")
	if project == "" {
		log.Print("ai: GOOGLE_CLOUD_PROJECT is not set; AI features are disabled")
		return nil
	}
	location := getenv("GOOGLE_CLOUD_LOCATION", "asia-northeast1")
	model := getenv("GEMINI_MODEL", "gemini-3.8-flash")
	client, err := gemini.New(context.Background(), project, location, model)
	if err != nil {
		log.Printf("ai: init failed; AI features are disabled: %v", err)
		return nil
	}
	log.Printf("ai: using %s in %s", model, location)
	return client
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
