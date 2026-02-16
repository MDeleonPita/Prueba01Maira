package user

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
	mocks "github.com/z-repos/template-api-go/internal/mocks/services"
	"go.uber.org/mock/gomock"
)

func TestHTTPHandler_GetUser(t *testing.T) {
	type args struct {
		userID string
	}

	type want struct {
		statusCode int
		user       *userDomain.User
		err        error
	}

	tests := []struct {
		name string
		args func() *args
		mock func(m *mocks.MockICollectorService, args *args, want *want)
		want func() *want
	}{
		{
			name: "should get user successfully",
			args: func() *args {
				return &args{
					userID: "123",
				}
			},
			want: func() *want {
				return &want{
					statusCode: http.StatusOK,
					user: &userDomain.User{
						ID:   "123",
						Name: "John Doe",
					},
					err: nil,
				}
			},
			mock: func(m *mocks.MockICollectorService, args *args, want *want) {
				m.EXPECT().GetUser(gomock.Any(), args.userID).Return(want.user, want.err)
			},
		},
		{
			name: "should return error when service fails",
			args: func() *args {
				return &args{
					userID: "456",
				}
			},
			want: func() *want {
				return &want{
					statusCode: http.StatusInternalServerError,
					user:       nil,
					err:        errors.New("service error"),
				}
			},
			mock: func(m *mocks.MockICollectorService, args *args, want *want) {
				m.EXPECT().GetUser(gomock.Any(), args.userID).Return(want.user, want.err)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mockCtrl := gomock.NewController(t)
			defer mockCtrl.Finish()

			mockCollectorService := mocks.NewMockICollectorService(mockCtrl)

			args := test.args()
			want := test.want()

			test.mock(mockCollectorService, args, want)

			handler := NewHTTPHandler(mockCollectorService)

			// Crear request simulado
			req := httptest.NewRequest(http.MethodGet, "/users/"+args.userID, nil)
			req = mux.SetURLVars(req, map[string]string{"id": args.userID})

			// Crear response recorder
			rr := httptest.NewRecorder()

			// Ejecutar el handler
			handler.GetUser(rr, req)

			// Verificar el status code
			assert.Equal(t, want.statusCode, rr.Code)

			// Verificar el body si es éxito
			if want.statusCode == http.StatusOK {
				var got userDomain.User
				err := json.Unmarshal(rr.Body.Bytes(), &got)
				assert.NoError(t, err)
				assert.Equal(t, want.user, &got)
			}
		})
	}
}
