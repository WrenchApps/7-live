package main

import (
	"database/sql"
	_ "github.com/lib/pq"
	"log"
	"net/http"
	"os"
	"seven/identity/internal/controllers"
	"seven/identity/internal/infra/repositories"
	"seven/identity/internal/usecases/getprofile"
	"seven/identity/internal/usecases/login"
	"seven/identity/internal/usecases/logout"
	"seven/identity/internal/usecases/register"
	"seven/identity/internal/usecases/saveprofile"
	"seven/identity/internal/usecases/session"
	"time"
)

func main() {
	ttl, err := time.ParseDuration(os.Getenv("SESSION_TTL"))
	if err != nil || ttl <= 0 {
		log.Fatal("invalid SESSION_TTL")
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	s := repositories.Store{DB: db}
	api := controllers.API{
		Register: register.New(s), Login: login.New(s, ttl),
		Session: session.New(s), Logout: logout.New(s),
		GetProfile: getprofile.New(s), SaveProfile: saveprofile.New(s),
		Secure: os.Getenv("COOKIE_SECURE") != "false",
	}
	server := http.Server{Addr: ":8080", Handler: api, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(server.ListenAndServe())
}
