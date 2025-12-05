package repository

import (
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/domain"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/ports"
	"gorm.io/gorm"
)

type GormRepository struct {
	db *gorm.DB
}

func NewGormRepository(db *gorm.DB) ports.BlogRepository {
	return &GormRepository{db: db}
}

func (r *GormRepository) CreateUser(user *domain.User) error {
	return r.db.Create(user).Error
}

func (r *GormRepository) GetUserByUsername(username string) (*domain.User, error) {
	var user domain.User
	err := r.db.Where("username = ?", username).First(&user).Error
	return &user, err
}

func (r *GormRepository) CreatePost(post *domain.Post) error {
	return r.db.Create(post).Error
}

func (r *GormRepository) GetPostByID(id uint) (*domain.Post, error) {
	var post domain.Post
	err := r.db.Preload("Comments").First(&post, id).Error
	return &post, err
}

func (r *GormRepository) ListPosts() ([]domain.Post, error) {
	var posts []domain.Post
	err := r.db.Find(&posts).Error
	return posts, err
}

// Implementasi Transaction: Hapus Post beserta Comments-nya
func (r *GormRepository) DeletePostWithTransaction(postID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 1. Hapus comments terkait
		if err := tx.Where("post_id = ?", postID).Delete(&domain.Comment{}).Error; err != nil {
			return err
		}
		// 2. Hapus post
		if err := tx.Delete(&domain.Post{}, postID).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *GormRepository) CreateComment(comment *domain.Comment) error {
	return r.db.Create(comment).Error
}
