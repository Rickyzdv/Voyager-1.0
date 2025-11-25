package main

import (
	"log"
	"net/http"
	"os"

	appdb "backend/internal/db"
	apphttp "backend/internal/http"
)

func main() {
	// 1) Inicializar conexión a Postgres
	appdb.Init()

	// 2) Crear router HTTP
	router := apphttp.NewRouter()

	// 3) Leer puerto de APP_PORT o usar 8080
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("El proyecto está en el puerto :%s\n", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatal(err)
	}
}
