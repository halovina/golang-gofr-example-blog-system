package handlers_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/halovina/golang-gofr-example-blog-system/internal/adapters/handlers"
	"github.com/halovina/golang-gofr-example-blog-system/internal/core/domain"
	"github.com/halovina/golang-gofr-example-blog-system/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
	"gofr.dev/pkg/gofr"
)

// MockRequest implements the Request interface for testing
type MockRequest struct {
	*http.Request
	params map[string]string
}

func (m *MockRequest) HostName() string {
	if m.Request != nil {
		return m.Request.Host
	}

	return ""
}

func (m *MockRequest) Params(s string) []string {
	if m.Request != nil {
		return m.Request.URL.Query()[s]
	}

	return nil
}

func NewMockRequest(req *http.Request) *MockRequest {
	// Parse query parameters
	queryParams := make(map[string]string)
	for k, v := range req.URL.Query() {
		if len(v) > 0 {
			queryParams[k] = v[0]
		}
	}

	return &MockRequest{
		Request: req,
		params:  queryParams,
	}
}

// Param returns URL query parameters
func (m *MockRequest) Param(key string) string {
	return m.params[key]
}

// PathParam returns URL path parameters
func (m *MockRequest) PathParam(key string) string {
	return ""
}

// Bind implements the Bind method required by the Request interface
func (m *MockRequest) Bind(i any) error {
	return nil
}

// createTestContext membuat context GoFr manual untuk unit testing handler.
// Kita inject *http.Request agar c.Bind() bisa berfungsi membaca body.
// func createTestContext(method, url string, body interface{}) *gofr.Context {
// 	var reqBody *bytes.Reader
// 	if body != nil {
// 		b, _ := json.Marshal(body)
// 		reqBody = bytes.NewReader(b)
// 	} else {
// 		reqBody = bytes.NewReader([]byte{})
// 	}
// 	req := httptest.NewRequest(method, url, reqBody)
// 	req.Header.Set("Content-Type", "application/json")
// 	mockReq := NewMockRequest(req)

// 	// var c *container.Container
// 	// if mockContainer != nil {
// 	// 	c = mockContainer
// 	// } else {
// 	// 	c = &container.Container{Logger: logging.NewLogger(logging.DEBUG)}
// 	// }

// 	// logger := c.Logger

// 	return &gofr.Context{
// 		Context:   req.Context(),
// 		Request:   mockReq,
// 		Container: nil,
// 		// ContextLogger: *logging.NewContextLogger(req.Context(), logger),
// 	}
// }

func createTestContext(method, target string, body interface{}) *gofr.Context {
	var reqBody *bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		reqBody = bytes.NewReader(b)
	} else {
		reqBody = bytes.NewReader([]byte{})
	}

	req := httptest.NewRequest(method, target, reqBody)
	req.Header.Set("Content-Type", "application/json")
	mockReq := NewMockRequest(req)

	// Inisialisasi struct gofr.Context secara manual
	return &gofr.Context{Request: mockReq}
}

func TestHttpHandler_Register(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockBlogService(ctrl)
	h := handlers.NewHTTPHandler(mockSvc)

	tests := []struct {
		desc        string
		reqBody     interface{}
		mock        func()
		expResp     interface{}
		expErr      bool
		expErrMatch string
	}{
		{
			desc:    "Success Register",
			reqBody: domain.User{Username: "user", Password: "pass"},
			mock: func() {
				mockSvc.EXPECT().Register("user", "pass").Return(gomock.Any())
			},
			expResp: "User registered successfully",
			expErr:  false,
		},
		{
			desc:    "Failed Register - Service Error",
			reqBody: domain.User{Username: "user", Password: "pass"},
			mock: func() {
				mockSvc.EXPECT().Register("user", "pass").Return(errors.New("service error"))
			},
			expResp:     nil,
			expErr:      true,
			expErrMatch: "service error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			ctx := createTestContext(http.MethodPost, "/register", tt.reqBody)
			tt.mock()

			// Panggil handler langsung
			resp, err := h.Register(ctx)

			if tt.expErr {
				assert.Error(t, err)
				if tt.expErrMatch != "" {
					assert.Contains(t, err.Error(), tt.expErrMatch)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expResp, resp)
			}
		})
	}
}

func TestHttpHandler_CreatePost(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockSvc := mocks.NewMockBlogService(ctrl)
	h := handlers.NewHTTPHandler(mockSvc)

	tests := []struct {
		desc    string
		reqBody domain.Post
		mock    func()
		expResp domain.Post // Handler return type
		expErr  bool
	}{
		{
			desc:    "Success Create Post",
			reqBody: domain.Post{Title: "My Post", Content: "Content"},
			mock: func() {
				mockSvc.EXPECT().CreatePost(gomock.Any()).Return(gomock.Any()).AnyTimes()
			},
			// Handler logic in your code sets ID, but returns the struct.
			// Check logic in handler implementation: it returns `post` struct.
			expResp: domain.Post{Title: "My Post", Content: "Content", AuthorID: 1},
			expErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			ctx := createTestContext(http.MethodPost, "/posts", tt.reqBody)
			tt.mock()

			resp, err := h.CreatePost(ctx)

			if tt.expErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				// Assert specific fields because struct comparison might fail on zero values vs nil slices if not careful
				r, ok := resp.(domain.Post)
				assert.True(t, ok)
				assert.Equal(t, tt.expResp.Title, r.Title)
			}
		})
	}
}
