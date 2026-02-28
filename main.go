package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	database "shared/database/generated"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"golang.org/x/crypto/bcrypt"
)

var DB *sql.DB
var Queries *database.Queries

// The secret key used to sign our tokens. In production, THIS MUST BE AN ENV VARIABLE!
var jwtSecret = []byte(os.Getenv("JWT_SECRET"))

// Structs for parsing incoming JSON requests
type AuthRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func InitDB() {
	user := os.Getenv("POSTGRES_USER")
	if user == "" {
		user = "postgres"
	}
	password := os.Getenv("POSTGRES_PASSWORD")
	if password == "" {
		password = "postgres"
	}
	dbName := os.Getenv("POSTGRES_DB")
	if dbName == "" {
		dbName = "nexus_chat"
	}

	connStr := "postgres://" + user + ":" + password + "@postgres-db:5432/" + dbName + "?sslmode=disable"

	var err error
	DB, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("❌ Auth Service DB connection failed: %v", err)
	}

	log.Println("⏳ Auth Service waiting for Database...")
	for i := 0; i < 10; i++ {
		if err = DB.Ping(); err == nil {
			break
		}
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("❌ Auth Service DB ping failed: %v", err)
	}

	// Notice: We do NOT run migrations here. The API Hub handles that!
	Queries = database.New(DB)
	log.Println("🐘 Auth Service connected to PostgreSQL!")
}

// 1. REGISTER ENDPOINT
func registerHandler(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Hash the password (Cost 10 is a good balance of security/speed)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		http.Error(w, "Failed to hash password", http.StatusInternalServerError)
		return
	}

	// Create the user in Postgres
	user, err := Queries.CreateUser(context.Background(), database.CreateUserParams{
		ID:           uuid.New().String(),
		Username:     req.Username,
		PasswordHash: string(hashedPassword),
	})
	if err != nil {
		http.Error(w, "Username already exists", http.StatusConflict)
		return
	}

	log.Printf("👤 New user registered: %s", user.Username)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "User registered successfully!"})
}

// 2. LOGIN ENDPOINT
func loginHandler(w http.ResponseWriter, r *http.Request) {
	var req AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Fetch user from DB
	user, err := Queries.GetUserByUsername(context.Background(), req.Username)
	if err != nil {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Compare the provided password with the stored hash
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}

	// Success! Generate a JWT Token that expires in 24 hours
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id":  user.ID,
		"username": user.Username,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	log.Printf("🔑 User logged in: %s", user.Username)
	json.NewEncoder(w).Encode(map[string]string{
		"token":    tokenString,
		"user_id":  user.ID,
		"username": user.Username,
	})
}

func main() {
	InitDB()

	http.HandleFunc("/auth/register", registerHandler)
	http.HandleFunc("/auth/login", loginHandler)

	// We use port 8081 so it doesn't clash with the API Hub on 8080!
	log.Println("🛡️ Auth Service listening on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
