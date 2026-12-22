package main

import (
	"database/sql"
	_ "github.com/lib/pq"
	"log"
	"net/http"
	"os"
	"seven/habits/internal/controllers"
	"seven/habits/internal/infra/repositories"
	"seven/habits/internal/usecases"
	"time"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	s := repositories.Store{DB: db}
	api := controllers.API{
		History:  usecases.History{Reader: s},
		Sessions: s, Today: usecases.Today{Reader: s}, Create: usecases.Create{Store: s},
		Record: usecases.Record{Store: s}, Target: usecases.ChangeTarget{Store: s}, Archive: usecases.Archive{Store: s},
	}
	server := http.Server{Addr: ":8080", Handler: api, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second}
	log.Fatal(server.ListenAndServe())
}
