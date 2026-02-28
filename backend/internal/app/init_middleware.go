package app

import (
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/handler/middleware"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/jwt"
	"google.golang.org/grpc"
)

var authPublicMethods = []string{
	"/rek.procurement.v1.AuthService/Login",
}

var adminOnlyMethods = map[string]struct{}{
	"/rek.procurement.v1.AdminUserService/CreateUser":       {},
	"/rek.procurement.v1.AdminUserService/ListUsers":       {},
	"/rek.procurement.v1.AdminUserService/SetUserBlocked":   {},
	"/rek.procurement.v1.AdminUserService/DeleteUser":      {},
	"/rek.procurement.v1.CatalogService/AdminCreateCatalogItem": {},
	"/rek.procurement.v1.CatalogService/AdminUpdateCatalogItem": {},
	"/rek.procurement.v1.CatalogService/AdminDeleteCatalogItem": {},
	"/rek.procurement.v1.AuditService/ListAudit":           {},
}

type MiddlewareList struct {
	Unary  []grpc.UnaryServerInterceptor
	Stream []grpc.StreamServerInterceptor
}

func (ml *MiddlewareList) init(cfg config.Config, tokens jwt.TokenService) error {
	authInterceptor := middleware.NewAuthInterceptor(tokens, authPublicMethods)
	rbacInterceptor := middleware.RequireAdmin(adminOnlyMethods)
	ml.Unary = []grpc.UnaryServerInterceptor{
		authInterceptor.Unary(),
		rbacInterceptor,
	}
	ml.Stream = nil
	return nil
}
