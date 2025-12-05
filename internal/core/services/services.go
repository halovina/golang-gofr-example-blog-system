package services

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/domain"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/ports"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	repo      ports.BlogRepository
	jwtSecret []byte
}

func NewService(repo ports.BlogRepository, secret string) ports.BlogService {
	return &Service{repo: repo, jwtSecret: []byte(secret)}
}

func (s *Service) Register(username, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user := &domain.User{Username: username, Password: string(hashed)}
	return s.repo.CreateUser(user)
}

func (s *Service) Login(username, password string) (string, error) {
	user, err := s.repo.GetUserByUsername(username)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	// Generate JWT
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	return token.SignedString(s.jwtSecret)
}

func (s *Service) CreatePost(post *domain.Post) error {
	if post.Title == "" || post.Content == "" {
		return errors.New("title and content are required")
	}
	return s.repo.CreatePost(post)
}

func (s *Service) GetPost(id uint) (*domain.Post, error) {
	return s.repo.GetPostByID(id)
}

func (s *Service) GetAllPosts() ([]domain.Post, error) {
	return s.repo.ListPosts()
}

func (s *Service) DeletePost(id uint) error {
	return s.repo.DeletePostWithTransaction(id)
}

func (s *Service) AddComment(comment *domain.Comment) error {
	return s.repo.CreateComment(comment)
}
