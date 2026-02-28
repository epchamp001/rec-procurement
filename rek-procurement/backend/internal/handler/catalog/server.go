package catalog

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	catalogpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/catalog"
	commonpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/common"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/catalog"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/emptypb"
)

type CatalogServer struct {
	catalogpb.UnimplementedCatalogServiceServer
	svc *catalog.CatalogService
	log *zap.SugaredLogger
}

func NewCatalogServer(svc *catalog.CatalogService, log *zap.SugaredLogger) *CatalogServer {
	return &CatalogServer{svc: svc, log: log}
}

func (s *CatalogServer) RegisterGRPC(reg grpc.ServiceRegistrar) {
	catalogpb.RegisterCatalogServiceServer(reg, s)
}

func (s *CatalogServer) RegisterGateway(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
	return catalogpb.RegisterCatalogServiceHandlerFromEndpoint(ctx, mux, endpoint, opts)
}

func (s *CatalogServer) ListCatalog(ctx context.Context, req *catalogpb.ListCatalogRequest) (*catalogpb.ListCatalogResponse, error) {
	typ := protoCatalogTypeToDomain(req.GetType())
	items, err := s.svc.List(ctx, typ, req.GetOnlyActive(), req.GetLimit(), req.GetOffset())
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	out := make([]*commonpb.CatalogItem, len(items))
	for i, it := range items {
		out[i] = catalogItemToProto(it)
	}
	return &catalogpb.ListCatalogResponse{Items: out}, nil
}

func (s *CatalogServer) AdminCreateCatalogItem(ctx context.Context, req *catalogpb.AdminCreateCatalogItemRequest) (*catalogpb.CatalogItemResponse, error) {
	actorID, ok := domain.UserIDFromCtx(ctx)
	if !ok {
		return nil, errs.GrpcError(errs.New(errs.CodeUnauthorized, "missing user"))
	}
	item := &domain.CatalogItem{
		Type: protoCatalogTypeToDomain(req.GetType()),
		Code: req.GetCode(),
		Name: req.GetName(),
	}
	created, err := s.svc.AdminCreate(ctx, actorID, item)
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	return &catalogpb.CatalogItemResponse{Item: catalogItemToProto(created)}, nil
}

func (s *CatalogServer) AdminUpdateCatalogItem(ctx context.Context, req *catalogpb.AdminUpdateCatalogItemRequest) (*catalogpb.CatalogItemResponse, error) {
	actorID, ok := domain.UserIDFromCtx(ctx)
	if !ok {
		return nil, errs.GrpcError(errs.New(errs.CodeUnauthorized, "missing user"))
	}
	typ := protoCatalogTypeToDomain(req.GetType())
	item, err := s.svc.GetByID(ctx, req.GetId(), typ)
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	if req.Code != nil {
		item.Code = req.GetCode()
	}
	if req.Name != nil {
		item.Name = req.GetName()
	}
	if req.IsActive != nil {
		item.IsActive = req.GetIsActive()
	}
	updated, err := s.svc.AdminUpdate(ctx, actorID, item)
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	return &catalogpb.CatalogItemResponse{Item: catalogItemToProto(updated)}, nil
}

func (s *CatalogServer) AdminDeleteCatalogItem(ctx context.Context, req *catalogpb.AdminDeleteCatalogItemRequest) (*emptypb.Empty, error) {
	actorID, ok := domain.UserIDFromCtx(ctx)
	if !ok {
		return nil, errs.GrpcError(errs.New(errs.CodeUnauthorized, "missing user"))
	}
	if err := s.svc.AdminDelete(ctx, actorID, protoCatalogTypeToDomain(req.GetType()), req.GetId()); err != nil {
		return nil, errs.GrpcError(err)
	}
	return &emptypb.Empty{}, nil
}

func catalogItemToProto(c *domain.CatalogItem) *commonpb.CatalogItem {
	if c == nil {
		return nil
	}
	return &commonpb.CatalogItem{
		Id:       c.ID,
		Type:     domainCatalogTypeToProto(c.Type),
		Code:     c.Code,
		Name:     c.Name,
		IsActive: c.IsActive,
	}
}

func protoCatalogTypeToDomain(t commonpb.CatalogType) domain.CatalogType {
	switch t {
	case commonpb.CatalogType_CATALOG_TYPE_CATEGORY:
		return domain.CatalogTypeCategory
	case commonpb.CatalogType_CATALOG_TYPE_UNIT:
		return domain.CatalogTypeUnit
	case commonpb.CatalogType_CATALOG_TYPE_CURRENCY:
		return domain.CatalogTypeCurrency
	default:
		return ""
	}
}

func domainCatalogTypeToProto(t domain.CatalogType) commonpb.CatalogType {
	switch t {
	case domain.CatalogTypeCategory:
		return commonpb.CatalogType_CATALOG_TYPE_CATEGORY
	case domain.CatalogTypeUnit:
		return commonpb.CatalogType_CATALOG_TYPE_UNIT
	case domain.CatalogTypeCurrency:
		return commonpb.CatalogType_CATALOG_TYPE_CURRENCY
	default:
		return commonpb.CatalogType_CATALOG_TYPE_UNSPECIFIED
	}
}
