package audit

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	auditpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/audit"
	commonpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/common"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/domain"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/usecase/audit"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
	"go.uber.org/zap"
	"google.golang.org/grpc"
)

type AuditServer struct {
	auditpb.UnimplementedAuditServiceServer
	svc *audit.AuditService
	log *zap.SugaredLogger
}

func NewAuditServer(svc *audit.AuditService, log *zap.SugaredLogger) *AuditServer {
	return &AuditServer{svc: svc, log: log}
}

func (s *AuditServer) RegisterGRPC(reg grpc.ServiceRegistrar) {
	auditpb.RegisterAuditServiceServer(reg, s)
}

func (s *AuditServer) RegisterGateway(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error {
	return auditpb.RegisterAuditServiceHandlerFromEndpoint(ctx, mux, endpoint, opts)
}

func (s *AuditServer) ListAudit(ctx context.Context, req *auditpb.ListAuditRequest) (*auditpb.ListAuditResponse, error) {
	f := domain.AuditListFilter{
		Action:     req.GetAction(),
		EntityType: req.GetEntityType(),
		DateFrom:   req.GetDateFrom(),
		DateTo:     req.GetDateTo(),
		Limit:      req.GetLimit(),
		Offset:     req.GetOffset(),
	}
	if req.ActorUserId != nil {
		f.ActorUserID = req.ActorUserId
	}
	items, total, err := s.svc.List(ctx, f)
	if err != nil {
		return nil, errs.GrpcError(err)
	}
	out := make([]*commonpb.AuditEntry, len(items))
	for i, a := range items {
		out[i] = auditEntryToProto(a)
	}
	return &auditpb.ListAuditResponse{Items: out, Total: total}, nil
}

func auditEntryToProto(a *domain.AuditLog) *commonpb.AuditEntry {
	if a == nil {
		return nil
	}
	e := &commonpb.AuditEntry{
		Id:         a.ID,
		Action:     a.Action,
		EntityType: a.EntityType,
		EntityId:   a.EntityID,
		CreatedAt:  a.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	if a.ActorUserID != nil {
		e.ActorUserId = a.ActorUserID
	}
	if len(a.Meta) > 0 {
		e.MetaJson = string(a.Meta)
	}
	return e
}
