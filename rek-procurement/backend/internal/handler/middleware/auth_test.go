package middleware

import (
	"context"
	"testing"

	"github.com/gojuno/minimock/v3"
	"github.com/stretchr/testify/assert"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/jwt"
	jwtmock "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/jwt/mocks"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func TestAuthInterceptor_Unary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		public     bool
		metadata   map[string]string
		jwtParse   func() (*jwt.Claims, error)
		wantErr    bool
		wantCode   codes.Code
	}{
		{
			name:   "public method no auth",
			public: true,
			metadata: nil,
			wantErr: false,
		},
		{
			name:     "no token",
			public:   false,
			metadata: map[string]string{},
			wantErr:  true,
			wantCode: codes.Unauthenticated,
		},
		{
			name:   "valid token",
			public: false,
			metadata: map[string]string{"authorization": "Bearer valid-token"},
			jwtParse: func() (*jwt.Claims, error) {
				return &jwt.Claims{UserID: 1, Role: "admin"}, nil
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := minimock.NewController(t)
			jwtSvc := jwtmock.NewTokenServiceMock(ctrl)
			publicList := []string{}
			if tt.public {
				publicList = append(publicList, "/svc/Method")
			}
			interceptor := NewAuthInterceptor(jwtSvc, publicList)
			handler := func(ctx context.Context, req interface{}) (interface{}, error) {
				if !tt.public {
					_, ok := domain.UserIDFromCtx(ctx)
					assert.True(t, ok, "user id in context")
				}
				return "ok", nil
			}
			callCtx := context.Background()
			if tt.metadata != nil {
				callCtx = metadata.NewIncomingContext(callCtx, metadata.New(tt.metadata))
			}
			if tt.jwtParse != nil {
				claims, _ := tt.jwtParse()
				jwtSvc.ParseAccessTokenMock.Expect("valid-token").Return(claims, nil)
			}
			info := &grpc.UnaryServerInfo{FullMethod: "/svc/Method"}
			got, err := interceptor.Unary()(callCtx, nil, info, handler)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.wantCode != 0 {
					st, ok := status.FromError(err)
					assert.True(t, ok)
					assert.Equal(t, tt.wantCode, st.Code())
				}
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, "ok", got)
		})
	}
}

func TestRequireAdmin_Unary(t *testing.T) {
	t.Parallel()
	adminMethods := map[string]struct{}{"/rek.procurement.v1.AdminUserService/CreateUser": {}}

	tests := []struct {
		name     string
		method   string
		roleInCtx domain.Role
		hasRole  bool
		wantErr  bool
		wantCode codes.Code
	}{
		{"non_admin_method_passes", "/other/Method", domain.RoleViewer, true, false, 0},
		{"admin_method_with_admin_ok", "/rek.procurement.v1.AdminUserService/CreateUser", domain.RoleAdmin, true, false, 0},
		{"admin_method_with_viewer_denied", "/rek.procurement.v1.AdminUserService/CreateUser", domain.RoleViewer, true, true, codes.PermissionDenied},
		{"admin_method_no_role_denied", "/rek.procurement.v1.AdminUserService/CreateUser", "", false, true, codes.PermissionDenied},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			interceptor := RequireAdmin(adminMethods)
			ctx := context.Background()
			if tt.hasRole {
				ctx = domain.WithRole(ctx, tt.roleInCtx)
			}
			handler := func(ctx context.Context, req interface{}) (interface{}, error) { return "ok", nil }
			info := &grpc.UnaryServerInfo{FullMethod: tt.method}
			got, err := interceptor(ctx, nil, info, handler)
			if tt.wantErr {
				assert.Error(t, err)
				st, ok := status.FromError(err)
				assert.True(t, ok)
				assert.Equal(t, tt.wantCode, st.Code())
				return
			}
			assert.NoError(t, err)
			assert.Equal(t, "ok", got)
		})
	}
}
