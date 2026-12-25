//go:build !js

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	port := flag.Int("port", 8080, "локальный порт сервера")
	host := flag.String("host", "127.0.0.1", "адрес прослушивания сервера")
	dbPath := flag.String("db", defaultDatabasePath, "путь к личной базе SQLite")
	flag.Parse()
	if *port < 1 || *port > 65535 {
		log.Fatal("Порт должен быть в диапазоне 1–65535")
	}
	if strings.TrimSpace(*host) == "" {
		log.Fatal("Адрес прослушивания не может быть пустым")
	}
	s, err := openStore(context.Background(), *dbPath)
	if err != nil {
		log.Fatalf("Не удалось открыть базу %q: %v", *dbPath, err)
	}
	s.classroom, err = desktopClassroomClient(*port)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		log.Printf("Google Classroom: %v", err)
	}
	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", *host, *port),
		Handler:           s.handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       30 * time.Second,
	}
	log.Printf("Study Flow — http://%s", server.Addr)
	err = server.ListenAndServe()
	if closeErr := s.db.Close(); closeErr != nil {
		log.Printf("SQLite: %v", closeErr)
	}
	log.Fatal(err)
}
