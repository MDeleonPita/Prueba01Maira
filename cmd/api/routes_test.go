package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	d "github.com/z-repos/template-api-go/dependencies"
	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
	mocks "github.com/z-repos/template-api-go/internal/mocks/services"
	"go.uber.org/mock/gomock"
)

func TestRoutes_GetUserByID(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		setupMock      func(m *mocks.MockICollectorService)
		expectedStatus int
		expectedUser   *userDomain.User
	}{
		{
			name:   "should route GET /users/{id} to user.NewHTTPHandler successfully",
			userID: "123",
			setupMock: func(m *mocks.MockICollectorService) {
				m.EXPECT().GetUser(gomock.Any(), "123").Return(&userDomain.User{
					ID:   "123",
					Name: "John Doe",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedUser: &userDomain.User{
				ID:   "123",
				Name: "John Doe",
			},
		},
		{
			name:   "should handle different user IDs correctly",
			userID: "456",
			setupMock: func(m *mocks.MockICollectorService) {
				m.EXPECT().GetUser(gomock.Any(), "456").Return(&userDomain.User{
					ID:   "456",
					Name: "Jane Smith",
				}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedUser: &userDomain.User{
				ID:   "456",
				Name: "Jane Smith",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Configurar el mock
			mockCtrl := gomock.NewController(t)
			defer mockCtrl.Finish()

			mockCollectorService := mocks.NewMockICollectorService(mockCtrl)
			tt.setupMock(mockCollectorService)

			// Reemplazar el servicio global con el mock
			originalService := d.CollectorService
			d.CollectorService = mockCollectorService
			defer func() {
				d.CollectorService = originalService
			}()

			// Crear la aplicación y configurar las rutas
			app := NewApplication()
			app.SetupRoutes()

			// Crear una petición HTTP de prueba
			req := httptest.NewRequest(http.MethodGet, "/users/"+tt.userID, nil)
			rr := httptest.NewRecorder()

			// Ejecutar la petición a través del router
			app.HttpServer.Router.ServeHTTP(rr, req)

			// Verificar el status code
			assert.Equal(t, tt.expectedStatus, rr.Code)

			// Verificar el body si es éxito
			if tt.expectedStatus == http.StatusOK && tt.expectedUser != nil {
				var got userDomain.User
				err := json.Unmarshal(rr.Body.Bytes(), &got)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUser.ID, got.ID)
				assert.Equal(t, tt.expectedUser.Name, got.Name)
			}
		})
	}
}

func TestRoutes_VerifyUserHandlerIsRegistered(t *testing.T) {
	// Este test verifica que la ruta existe y está registrada
	app := NewApplication()
	app.SetupRoutes()

	// Crear una petición a la ruta
	req := httptest.NewRequest(http.MethodGet, "/users/test-id", nil)
	rr := httptest.NewRecorder()

	// Ejecutar la petición
	app.HttpServer.Router.ServeHTTP(rr, req)

	// Verificar que la ruta está registrada (no devuelve 404)
	// Puede devolver 500 si el servicio no está inicializado, pero no 404
	assert.NotEqual(t, http.StatusNotFound, rr.Code,
		"La ruta /users/{id} debería estar registrada y manejada por user.NewHTTPHandler")
}
