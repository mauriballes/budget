package main

import (
	"log"
	"net/http"
	"os"

	"github.com/mauriballes/budget/internal/auth"
	"github.com/mauriballes/budget/internal/db"
	"github.com/mauriballes/budget/internal/httpapi"
	"github.com/mauriballes/budget/internal/jev"
	"github.com/mauriballes/budget/internal/ledger"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	dataDir := os.Getenv("DATA_DIR")
	if dataDir == "" {
		dataDir = "./data"
	}
	conn, err := db.Open(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	classifier := jev.New(os.Getenv("TYPESAFE_API_KEY"))
	if u := os.Getenv("JEV_BASE_URL"); u != "" {
		classifier.BaseURL = u // e2e points this at a local stub
	}
	srv := &httpapi.Server{
		Auth:       &auth.Store{DB: conn, AdminEmail: os.Getenv("ADMIN_EMAIL")},
		Ledger:     &ledger.Store{DB: conn},
		Classifier: classifier,
		Secret:     os.Getenv("SESSION_SECRET"),
	}
	log.Printf("listening on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, srv.Handler()))
}
