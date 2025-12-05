package handlers

import (
	"fmt"
	"strconv"

	"github.com/halovina/golang-gofr-example-blog-system/internal/core/domain"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/ports"
	"gofr.dev/pkg/gofr"
	"gofr.dev/pkg/gofr/http/response"
)

type HTTPHandler struct {
	svc ports.BlogService
}

func NewHTTPHandler(svc ports.BlogService) *HTTPHandler {
	return &HTTPHandler{svc: svc}
}

// Auth Handlers
func (h *HTTPHandler) Register(c *gofr.Context) (interface{}, error) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return nil, err
	}

	err := h.svc.Register(req.Username, req.Password)
	if err != nil {
		return nil, err
	}

	return response.Raw{Data: "User created successfully"}, nil
}

func (h *HTTPHandler) Login(c *gofr.Context) (interface{}, error) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.Bind(&req); err != nil {
		return nil, err
	}
	token, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		return nil, fmt.Errorf("AUTH_FAILED: %v", err)
	}
	return map[string]string{"token": token}, nil
}

// Post Handlers
func (h *HTTPHandler) CreatePost(c *gofr.Context) (interface{}, error) {
	// Ambil UserID dari Context (diset oleh Middleware JWT)
	userID := c.Context.Value("user_id")
	if userID == nil {
		return nil, fmt.Errorf("unauthorized")
	}

	var post domain.Post
	if err := c.Bind(&post); err != nil {
		return nil, err
	}

	post.AuthorID = uint(userID.(float64)) // JWT claims biasanya float64 saat di-unmarshal
	if err := h.svc.CreatePost(&post); err != nil {
		return nil, err
	}
	return post, nil
}

func (h *HTTPHandler) GetAllPosts(c *gofr.Context) (interface{}, error) {
	return h.svc.GetAllPosts()
}

func (h *HTTPHandler) DeletePost(c *gofr.Context) (interface{}, error) {
	idStr := c.PathParam("id")
	id, _ := strconv.Atoi(idStr)

	if err := h.svc.DeletePost(uint(id)); err != nil {
		return nil, err
	}
	return "Post deleted successfully", nil
}
