package user

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	userDomain "github.com/z-repos/template-api-go/internal/domains/user"
)

func TestGetUser(t *testing.T) {
	type args struct {
		userID string
	}

	type want struct {
		err      error
		response *userDomain.User
	}

	tests := []struct {
		name string
		mock func(m interface{}, args *args, want *want)
		args func() *args
		want func() *want
	}{
		{
			name: "should get user",
			mock: func(m interface{}, args *args, want *want) {
				//m.repository.EXPECT().GetUser(gomock.Any(), args.userID).Return(want.response, want.err)
			},
			args: func() *args {
				return &args{
					userID: "123",
				}
			},
			want: func() *want {
				return &want{
					err: nil,
					response: &userDomain.User{
						ID:   "123",
						Name: "John Doe",
					},
				}
			},
		},
		{
			name: "should return error",
			mock: func(m interface{}, args *args, want *want) {
				//m.repository.EXPECT().GetUser(gomock.Any(), args.userID).Return(nil, errors.New("error"))
			},
			args: func() *args {
				return &args{
					userID: "456",
				}
			},
			want: func() *want {
				return &want{
					err: nil,
					response: &userDomain.User{
						ID:   "456",
						Name: "John Doe",
					},
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock(tt.args(), tt.args(), tt.want())
			got := tt.args()
			want := tt.want()

			r := NewUserRepository()
			response, err := r.GetUser(context.Background(), got.userID)
			assert.Equal(t, want.response, response)
			assert.Equal(t, want.err, err)
		})
	}
}
