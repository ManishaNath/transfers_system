package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gorilla/mux"
	"transfers-system/database"
	"transfers-system/handlers"
)

func main() {
	// Configuration from environment or flags
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "transfers")
	port := getEnv("PORT", "8080")

	flag.StringVar(&dbHost, "db-host", dbHost, "Database host")
	flag.StringVar(&dbPort, "db-port", dbPort, "Database port")
	flag.StringVar(&dbUser, "db-user", dbUser, "Database user")
	flag.StringVar(&dbPassword, "db-password", dbPassword, "Database password")
	flag.StringVar(&dbName, "db-name", dbName, "Database name")
	flag.StringVar(&port, "port", port, "HTTP server port")
	flag.Parse()

	// Create logger
	logger := log.New(os.Stdout, "[transfers-system] ", log.LstdFlags|log.Lshortfile)

	// Connect to database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		dbHost, dbPort, dbUser, dbPassword, dbName)

	db, err := database.New(dsn)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	logger.Println("Connected to database successfully")

	// Initialize schema
	if err := db.InitSchema(); err != nil {
		logger.Fatalf("Failed to initialize database schema: %v", err)
	}

	logger.Println("Database schema initialized")

	// Create router and handlers
	router := mux.NewRouter()
	h := handlers.New(db, logger)

	// Register routes
	router.HandleFunc("/health", h.Health).Methods(http.MethodGet)
	router.HandleFunc("/accounts", h.CreateAccount).Methods(http.MethodPost)
	router.HandleFunc("/accounts/{account_id}", h.GetAccount).Methods(http.MethodGet)
	router.HandleFunc("/transactions", h.SubmitTransaction).Methods(http.MethodPost)

	// Add middleware for logging
	router.Use(loggingMiddleware(logger))

	// Start server
	addr := ":" + port
	logger.Printf("Starting server on %s", addr)

	if err := http.ListenAndServe(addr, router); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("Server error: %v", err)
	}
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(logger *log.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			logger.Printf("%s %s %s", r.Method, r.RequestURI, r.RemoteAddr)
			next.ServeHTTP(w, r)
		})
	}
}
