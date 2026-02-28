package middleware

import (
	"context"

	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/helpers"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/jwt"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type AuthInterceptor struct {
	jwt           jwt.TokenService
	publicMethods map[string]struct{}
}

func NewAuthInterceptor(jwt jwt.TokenService, publicMethods []string) *AuthInterceptor {
	m := make(map[string]struct{}, len(publicMethods))
	for _, p := range publicMethods {
		m[p] = struct{}{}
	}
	return &AuthInterceptor{jwt: jwt, publicMethods: m}
}

func (a *AuthInterceptor) Unary() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if _, ok := a.publicMethods[info.FullMethod]; ok {
			return handler(ctx, req)
		}
		md, _ := metadata.FromIncomingContext(ctx)
		authHeader := helpers.First(md.Get("authorization"))
		if authHeader == "" {
			authHeader = helpers.First(md.Get("grpcgateway-authorization"))
		}
		if authHeader == "" {
			return nil, status.Error(codes.Unauthenticated, "missing Authorization header")
		}
		token, ok := helpers.ParseBearer(authHeader)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "invalid bearer format")
		}
		claims, err := a.jwt.ParseAccessToken(token)
		if err != nil || claims == nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}
		ctx = domain.WithUserID(ctx, claims.UserID)
		ctx = domain.WithRole(ctx, domain.Role(claims.Role))
		return handler(ctx, req)
	}
}
