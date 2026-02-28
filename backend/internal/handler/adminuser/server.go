package adminuser

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	admin_userpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/admin_user"
	commonpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/common"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/adminuser"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type AdminUserServer struct {
	admin_userpb.UnimplementedAdminUserServiceServer
	svc *adminuser.AdminUserService
	log *zap.SugaredLogger
}

func NewAdminUserServer(svc *adminuser.AdminUserService, log *zap.SugaredLogger) *AdminUserServer {
	return &AdminUserServer{svc: svc, log: log}
}

func (s *AdminUserServer) RegisterGRPC(reg grpc.ServiceRegistrar) {
	admin_userpb.RegisterAdminUserServiceServer(reg, s)
}

func (s *AdminUserServer) RegisterGateway(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
	return admin_userpb.RegisterAdminUserServiceHandlerFromEndpoint(ctx, mux, endpoint, opts)
}

func (s *AdminUserServer) CreateUser(ctx context.Context, req *admin_userpb.CreateUserRequest) (*admin_userpb.UserResponse, error) {
	actorID, ok := domain.UserIDFromCtx(ctx)
	if !ok {
		return nil, errs.GrpcError(errs.New(errs.CodeUnauthorized, "missing user"))
	}
	role := protoRoleToDomain(req.GetRole())
	u, err := s.svc.CreateUser(ctx, actorID, req.GetLogin(), req.GetPassword(), role)
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	return &admin_userpb.UserResponse{User: userToProto(u)}, nil
}

func (s *AdminUserServer) ListUsers(ctx context.Context, req *admin_userpb.ListUsersRequest) (*admin_userpb.ListUsersResponse, error) {
	f := domain.UserListFilter{
		Search: req.GetSearch(),
		Role:   protoRoleToDomain(req.GetRole()),
		Limit:  req.GetLimit(),
		Offset: req.GetOffset(),
	}
	if req.IsBlocked != nil {
		b := req.GetIsBlocked()
		f.IsBlocked = &b
	}
	users, total, err := s.svc.ListUsers(ctx, f)
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	out := make([]*commonpb.User, len(users))
	for i, u := range users {
		out[i] = userToProto(u)
	}
	return &admin_userpb.ListUsersResponse{Users: out, Total: total}, nil
}

func (s *AdminUserServer) SetUserBlocked(ctx context.Context, req *admin_userpb.SetUserBlockedRequest) (*admin_userpb.UserResponse, error) {
	actorID, ok := domain.UserIDFromCtx(ctx)
	if !ok {
		return nil, errs.GrpcError(errs.New(errs.CodeUnauthorized, "missing user"))
	}
	u, err := s.svc.SetBlocked(ctx, actorID, req.GetId(), req.GetBlocked())
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	return &admin_userpb.UserResponse{User: userToProto(u)}, nil
}

func (s *AdminUserServer) DeleteUser(ctx context.Context, req *admin_userpb.DeleteUserRequest) (*emptypb.Empty, error) {
	actorID, ok := domain.UserIDFromCtx(ctx)
	if !ok {
		return nil, errs.GrpcError(errs.New(errs.CodeUnauthorized, "missing user"))
	}
	if err := s.svc.DeleteUser(ctx, actorID, req.GetId()); err != nil {
		return nil, errs.GrpcError(err)
	}
	return &emptypb.Empty{}, nil
}

func userToProto(u *domain.User) *commonpb.User {
	if u == nil {
		return nil
	}
	return &commonpb.User{
		Id:        u.ID,
		Login:     u.Login,
		Role:      domainRoleToProto(u.Role),
		IsBlocked: u.IsBlocked,
	}
}

func protoRoleToDomain(r commonpb.Role) domain.Role {
	switch r {
	case commonpb.Role_ROLE_ADMIN:
		return domain.RoleAdmin
	case commonpb.Role_ROLE_PURCHASER:
		return domain.RolePurchaser
	case commonpb.Role_ROLE_SUPPLIER:
		return domain.RoleSupplier
	case commonpb.Role_ROLE_VIEWER:
		return domain.RoleViewer
	default:
		return ""
	}
}

func domainRoleToProto(r domain.Role) commonpb.Role {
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
