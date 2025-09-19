package main

import (
	"log"
	"net/http"
	"os"

	"github.com/alanweeknd/admira-go-etl/internal/api"
)

func main() {
	s := api.NewServer()
	port := os.Getenv("PORT")
	if port == "" { port = "8080" }
	log.Printf("listening on :%s", port)
	http.ListenAndServe(":"+port, s.Routes())
}
