package main

import (
	"log"
	"net/http"
	"os"

	"example.com/field-observation-hub/internal/httpapi"
	"example.com/field-observation-hub/internal/service"
	"example.com/field-observation-hub/internal/store"
)

func main() {
	address := os.Getenv("FIELD_HUB_ADDR")
	if address == "" {
		address = ":8094"
	}
	app := service.New(store.NewMemory())
	server := &http.Server{Addr: address, Handler: httpapi.New(app).Handler()}
	log.Printf("field observation hub listening on %s", address)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
