package main

import (
	"context"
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
)

func main() {
	conn, err := db.Open()
	if err != nil {
		log.Fatalf("db: %v", err)
	}
	defer conn.Close()

	mux := http.NewServeMux()
	handler.New(conn).Register(mux)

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

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
