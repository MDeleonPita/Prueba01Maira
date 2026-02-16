package user

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
	mocks "github.com/z-repos/template-api-go/internal/mocks/repositories"
	"go.uber.org/mock/gomock"
)

func TestGetUser(t *testing.T) {
	type args struct {
		ctx context.Context
		id  string
	}

	type want struct {
		err  error
		user *userDomain.User
	}

	tests := []struct {
		name string
		mock func(m *mocks.MockIUserRepository, args *args, want *want)
		args func() *args
		want func() *want
	}{
		{
			name: "should get user",
			mock: func(m *mocks.MockIUserRepository, args *args, want *want) {
				m.EXPECT().GetUser(args.ctx, args.id).Return(want.user, want.err)
			},
			args: func() *args {
				return &args{
					ctx: context.Background(),
					id:  "123",
				}
			},
			want: func() *want {
				return &want{
					err: nil,
					user: &userDomain.User{
						ID:   "123",
						Name: "John Doe",
					},
				}
			},
		},
		{
			name: "should return error",
			mock: func(m *mocks.MockIUserRepository, args *args, want *want) {
				m.EXPECT().GetUser(args.ctx, args.id).Return(nil, errors.New("error"))
			},
			args: func() *args {
				return &args{
					ctx: context.Background(),
					id:  "123",
				}
			},
			want: func() *want {
				return &want{
					err:  errors.New("error"),
					user: nil,
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mockCtrl := gomock.NewController(t)
			defer mockCtrl.Finish()

			// Crear el mock del repositorio
			mockRepo := mocks.NewMockIUserRepository(mockCtrl)

			// Obtener argumentos y resultados esperados
			args := test.args()
			want := test.want()

			// Configurar el mock
			test.mock(mockRepo, args, want)

			// Crear el servicio con el mock
			service := NewUserService(mockRepo)

			// Ejecutar el método
			got, err := service.GetUser(args.ctx, args.id)

			// Verificar resultados
			assert.Equal(t, want.err, err)
			assert.Equal(t, want.user, got)
		})
	}
}
