package services_test

import (
	"errors"
	"testing"

	"github.com/halovina/golang-gofr-example-blog-system/internal/core/domain"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/services"
	"github.com/halovina/golang-gofr-example-blog-system/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
)

func TestService_Register(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockBlogRepository(ctrl)
	svc := services.NewService(mockRepo, "testsecret")

	t.Run("Success Register", func(t *testing.T) {
		mockRepo.EXPECT().CreateUser(gomock.Any()).Return(nil)
		err := svc.Register("user1", "pass1")
		assert.NoError(t, err)
	})

	t.Run("Failed Register - Repo Error", func(t *testing.T) {
		mockRepo.EXPECT().CreateUser(gomock.Any()).Return(errors.New("db error"))
		err := svc.Register("user1", "pass1")
		assert.Error(t, err)
	})
}

func TestService_Login(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockBlogRepository(ctrl)
	svc := services.NewService(mockRepo, "testsecret")

	// Setup hashed password for testing
	password := "secret"
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	mockUser := &domain.User{
		ID:       1,
		Username: "user1",
		Password: string(hashed),
	}

	t.Run("Success Login", func(t *testing.T) {
		mockRepo.EXPECT().GetUserByUsername("user1").Return(mockUser, nil)
		token, err := svc.Login("user1", password)
		assert.NoError(t, err)
		assert.NotEmpty(t, token)
	})

	t.Run("Failed Login - User Not Found", func(t *testing.T) {
		mockRepo.EXPECT().GetUserByUsername("unknown").Return(nil, errors.New("not found"))
		token, err := svc.Login("unknown", password)
		assert.Error(t, err)
		assert.Empty(t, token)
	})

	t.Run("Failed Login - Wrong Password", func(t *testing.T) {
		mockRepo.EXPECT().GetUserByUsername("user1").Return(mockUser, nil)
		token, err := svc.Login("user1", "wrongpass")
		assert.Error(t, err)
		assert.Equal(t, "invalid credentials", err.Error())
		assert.Empty(t, token)
	})
}

func TestService_CreatePost(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockBlogRepository(ctrl)
	svc := services.NewService(mockRepo, "test")

	t.Run("Success Create Post", func(t *testing.T) {
		post := &domain.Post{Title: "Title", Content: "Content"}
		mockRepo.EXPECT().CreatePost(post).Return(nil)
		err := svc.CreatePost(post)
		assert.NoError(t, err)
	})

	t.Run("Failed Create Post - Validation Error", func(t *testing.T) {
		post := &domain.Post{Title: "", Content: "Content"}
		// Repo should NOT be called
		err := svc.CreatePost(post)
		assert.Error(t, err)
		assert.Equal(t, "title and content are required", err.Error())
	})
}

func TestService_GetPosts(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockBlogRepository(ctrl)
	svc := services.NewService(mockRepo, "testsecret")

	t.Run("Success Get Posts", func(t *testing.T) {
		expectedPosts := []domain.Post{{Title: "Post 1"}}
		// mockRepo.EXPECT().GetAllPosts().Return(expectedPosts, nil)
		mockRepo.EXPECT().ListPosts().Return(expectedPosts, nil)
		posts, err := svc.GetAllPosts()
		assert.NoError(t, err)
		assert.Equal(t, expectedPosts, posts)
	})
}

func TestService_AddComment(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := mocks.NewMockBlogRepository(ctrl)
	svc := services.NewService(mockRepo, "testsecret")

	t.Run("Success Add Comment", func(t *testing.T) {
		comment := &domain.Comment{Content: "Nice", PostID: 1}
		mockRepo.EXPECT().CreateComment(comment).Return(nil)
		err := svc.AddComment(comment)
		assert.NoError(t, err)
	})

	t.Run("Failed Add Comment - Validation", func(t *testing.T) {
		comment := &domain.Comment{Content: "", PostID: 1}
		mockRepo.EXPECT().CreateComment(gomock.Any()).Return(errors.New("validation error"))
		err := svc.AddComment(comment)
		assert.Error(t, err)
	})
}
