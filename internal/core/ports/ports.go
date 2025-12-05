package ports

import "github.com/halovina/golang-gofr-example-blog-system/internal/core/domain"

//go:generate mockgen -destination=mocks/mock_ports.go -package=mocks -source=ports.go

// Output Port: Database Repository
type BlogRepository interface {
	CreateUser(user *domain.User) error
	GetUserByUsername(username string) (*domain.User, error)

	CreatePost(post *domain.Post) error
	GetPostByID(id uint) (*domain.Post, error)
	ListPosts() ([]domain.Post, error)
	DeletePostWithTransaction(postID uint) error // Contoh Transaction

	CreateComment(comment *domain.Comment) error
}

// Input Port: Service Logic
type BlogService interface {
	Register(username, password string) error
	Login(username, password string) (string, error) // Return JWT

	CreatePost(post *domain.Post) error
	GetPost(id uint) (*domain.Post, error)
	GetAllPosts() ([]domain.Post, error)
	DeletePost(id uint) error

	AddComment(comment *domain.Comment) error
}
