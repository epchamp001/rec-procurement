package auth

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	authpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/auth"
	commonpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/common"
	authsvc "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/auth"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type AuthServer struct {
	authpb.UnimplementedAuthServiceServer
	svc *authsvc.AuthService
	log *zap.SugaredLogger
}

func NewAuthServer(svc *authsvc.AuthService, log *zap.SugaredLogger) *AuthServer {
	return &AuthServer{svc: svc, log: log}
}

func (s *AuthServer) RegisterGRPC(reg grpc.ServiceRegistrar) {
	authpb.RegisterAuthServiceServer(reg, s)
}

func (s *AuthServer) RegisterGateway(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
	return authpb.RegisterAuthServiceHandlerFromEndpoint(ctx, mux, endpoint, opts)
}

func (s *AuthServer) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	token, exp, err := s.svc.Login(ctx, req.GetLogin(), req.GetPassword())
	if err != nil {
		s.log.Warnw("Login failed", "login", req.GetLogin(), "error", err)
		return nil, errs.GrpcError(err)
	}
	s.log.Infow("Login success", "login", req.GetLogin())
	return &authpb.LoginResponse{AccessToken: token, ExpiresIn: exp}, nil
}

func (s *AuthServer) Me(ctx context.Context, req *authpb.MeRequest) (*authpb.MeResponse, error) {
	userID, ok := domain.UserIDFromCtx(ctx)
	if !ok {
		return nil, errs.GrpcError(errs.New(errs.CodeUnauthorized, "missing user context"))
	}
	u, err := s.svc.Me(ctx, userID)
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	return &authpb.MeResponse{User: userToProto(u)}, nil
}

func userToProto(u *domain.User) *commonpb.User {
	if u == nil {
		return nil
	}
	return &commonpb.User{
		Id:        u.ID,
		Login:     u.Login,
		Role:      roleToProto(u.Role),
		IsBlocked: u.IsBlocked,
	}
}

func roleToProto(r domain.Role) commonpb.Role {
	switch r {
	case domain.RoleAdmin:
		return commonpb.Role_ROLE_ADMIN
	case domain.RolePurchaser:
		return commonpb.Role_ROLE_PURCHASER
	case domain.RoleSupplier:
		return commonpb.Role_ROLE_SUPPLIER
	case domain.RoleViewer:
		return commonpb.Role_ROLE_VIEWER
	default:
		return commonpb.Role_ROLE_UNSPECIFIED
	}
}
