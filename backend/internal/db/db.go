package db

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"backend/internal/models" // 👈 importa tus modelos
)

// DB será nuestra conexión global a la base de datos
var DB *gorm.DB

// Init lee las variables de entorno y abre la conexión a Postgres
func Init() {
	// Carga variables de .env (si existe)
	_ = godotenv.Load()

	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	pass := os.Getenv("DB_PASSWORD")
	name := os.Getenv("DB_NAME")
	sslmode := os.Getenv("DB_SSLMODE")
	if sslmode == "" {
		sslmode = "disable"
	}

	// Debug para verificar que lo que lee Go es lo que esperamos
	log.Printf("DEBUG DB_HOST=%s DB_PORT=%s DB_USER=%s DB_NAME=%s", host, port, user, name)
	log.Printf("DEBUG len(DB_PASSWORD)=%d", len(pass))

	// Armamos el DSN exactamente como lo espera el driver de Postgres
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, pass, name, sslmode,
	)
	// OJO: si no quieres mostrar la contraseña, evita loggear el DSN completo
	log.Printf("DEBUG DSN=%s", dsn)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ Error conectando a Postgres: %v", err)
	}

	// 👉 Asignamos a la variable global
	DB = db
	log.Println("✅ Conexión a Postgres OK")

	// 👉 OPCIONAL: AutoMigrate (solo si quieres que GORM verifique/cree tablas)
	// Si prefieres controlar todo con tus scripts .sql, comenta este bloque.
	if err := DB.AutoMigrate(
		&models.User{},
		&models.Place{},
		&models.Trip{},
		&models.Experience{},
		&models.Comment{},
		&models.Favorite{},
		&models.Marker{},
	); err != nil {
		log.Fatalf("❌ Error en AutoMigrate: %v", err)
	}

	log.Println("✅ Migraciones (AutoMigrate) completadas")
}

// GetDB devuelve la referencia global, por si quieres usarla desde otros paquetes
func GetDB() *gorm.DB {
	if DB == nil {
		log.Println("WARN: GetDB llamado antes de Init; inicializando...")
		Init()
	}
	return DB
}
