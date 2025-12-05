package main

import (
	"fmt"
	"os"

	"net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/halovina/golang-gofr-example-blog-system/internal/adapters/handlers"
	"github.com/halovina/golang-gofr-example-blog-system/internal/adapters/repository"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/domain"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/services"
	"gofr.dev/pkg/gofr"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Simple JWT Middleware for GoFr
func JWTMiddleware(secret string) func(http.Handler) http.Handler {
	return func(inner http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip check for login/register/swagger
			if r.URL.Path == "/register" || r.URL.Path == "/login" || r.URL.Path == "/swagger" {
				inner.ServeHTTP(w, r)
				return
			}

			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Missing Auth Token", http.StatusUnauthorized)
				return
			}

			tokenString := authHeader[len("Bearer "):]
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				return []byte(secret), nil
			})

			if err != nil || !token.Valid {
				http.Error(w, "Invalid Token", http.StatusUnauthorized)
				return
			}

			// Set claims to context (GoFr uses standard context)
			if _, ok := token.Claims.(jwt.MapClaims); ok {
				inner.ServeHTTP(w, r)
				return
			}

			http.Error(w, "Invalid Token Claims", http.StatusUnauthorized)
		})
	}
}

func main() {
	// 1. Init GoFr
	app := gofr.New()

	// 2. Database Setup (GORM)
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=5432 sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		app.Logger().Errorf("Failed to connect to DB: %v", err)
	}

	// Auto Migrate
	db.AutoMigrate(&domain.User{}, &domain.Post{}, &domain.Comment{})

	// 3. Dependency Injection (Hexagonal Architecture Wiring)
	repo := repository.NewGormRepository(db)
	secret := "very-secret" // Should ideally be from env
	svc := services.NewService(repo, secret)
	h := handlers.NewHTTPHandler(svc)

	// 4. Routes

	app.POST("/register", h.Register)
	app.POST("/login", h.Login)

	app.GET("/posts", h.GetAllPosts)
	app.POST("/posts", h.CreatePost)
	app.DELETE("/posts/{id}", h.DeletePost)

	// 5. Swagger Configuration (GoFr will automatically serve openapi.json
	//    placed in the `static` folder at the path `/.well-known/swagger`)
	// Ensure the `static/openapi.json` file exists in your project root.

	// Start App
	app.Run()
}
