package middleware

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func RequireAdmin(adminMethods map[string]struct{}) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if _, adminOnly := adminMethods[info.FullMethod]; !adminOnly {
			return handler(ctx, req)
		}
		role, ok := domain.RoleFromCtx(ctx)
		if !ok || !role.IsAdmin() {
			return nil, status.Error(codes.PermissionDenied, "admin role required")
		}
		return handler(ctx, req)
	}
}
