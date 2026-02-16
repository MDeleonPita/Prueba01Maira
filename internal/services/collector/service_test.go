package collector

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
	mocks "github.com/z-repos/template-api-go/internal/mocks/services"
	"go.uber.org/mock/gomock"
)

func TestCollectorService_GetUser(t *testing.T) {
	type args struct {
		userID string
	}

	type want struct {
		err      error
		response *userDomain.User
	}

	tests := []struct {
		name string
		mock func(m *mocks.MockIUserService, args *args, want *want)
		args func() *args
		want func() *want
	}{
		{
			name: "should get user",
			mock: func(m *mocks.MockIUserService, args *args, want *want) {
				m.EXPECT().GetUser(context.Background(), args.userID).Return(want.response, want.err)
			},
			args: func() *args {
				return &args{
					userID: "123",
				}
			},
			want: func() *want {
				return &want{
					response: &userDomain.User{
						ID:   "123",
						Name: "John Doe",
					},
				}
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mockCtrl := gomock.NewController(t)

			mockRepo := mocks.NewMockIUserService(mockCtrl)

			args := test.args()
			want := test.want()

			test.mock(mockRepo, args, want)

			service := NewCollectorService(mockRepo)

			got, err := service.GetUser(context.Background(), args.userID)

			assert.Equal(t, want.err, err)
			assert.Equal(t, want.response, got)
		})
	}
}
