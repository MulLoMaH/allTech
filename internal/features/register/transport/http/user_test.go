package user_http_transport

import (
	"context"
	"net/http"
	"net/http/httptest"
	core_domain_user "solo/internal/core/domain"
	core_logger "solo/internal/core/logger"
	"strings"

	"testing"
)

// Фейковый сервис регистрации UserService

type MockUserService struct {
	RegisterFunc func( //Register(ctx context.Context, user core_domain_user.User, logger *core_logger.Logger) (core_domain_user.UserResponse, error)
		ctx context.Context,
		user core_domain_user.User,
		logger *core_logger.Logger,
	) (core_domain_user.UserResponse, error)
	GetFunc func(
		ctx context.Context,
		fullName string,
		logger *core_logger.Logger,
	) (core_domain_user.UserResponse, error)
}

// Реализуем интерфейс
// Подмена оригинального Register
func (m *MockUserService) Register(ctx context.Context, user core_domain_user.User, logger *core_logger.Logger) (core_domain_user.UserResponse, error) {
	return m.RegisterFunc(
		ctx,
		user,
		logger,
	)
}

// Подмена оригинального Get
func (m *MockUserService) GetUser(ctx context.Context,
	fullName string,
	logger *core_logger.Logger,
) (core_domain_user.UserResponse, error) {
	return m.GetFunc(
		ctx,
		fullName,
		logger,
	)
}

func TestRegister_Succces(t *testing.T) {
	// Создаем мок для проверки Register (подмена возвращающего значения из сервиса)
	mockService := &MockUserService{
		RegisterFunc: func(ctx context.Context, user core_domain_user.User, logger *core_logger.Logger) (core_domain_user.UserResponse, error) {
			return core_domain_user.UserResponse{
				Id:       1,
				FullName: "Ivan Ivanov",
				Login:    "Vanya123",
			}, nil
		},
	}

	// Создаем handler
	handler := UserHTTPTransport{
		userService: mockService,
		logger:      nil,
	}

	// Создаем http запрос
	body := `{
	"full_name":"Igor",
	"login":"igor",
	"password_hash":"123"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/public/register",
		strings.NewReader(body),
	)

}
