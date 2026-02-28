package procurement

import (
	"context"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	procurementpb "gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pb/rek_procurement/procurement"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	emptypb "google.golang.org/protobuf/types/known/emptypb"
)

type ProcurementServiceServer struct {
	procurementpb.UnimplementedProcurementServiceServer
	log *zap.SugaredLogger
}

func NewProcurementServiceServer(log *zap.SugaredLogger) *ProcurementServiceServer {
	return &ProcurementServiceServer{log: log}
}

func (h *ProcurementServiceServer) RegisterGRPC(reg grpc.ServiceRegistrar) {
	procurementpb.RegisterProcurementServiceServer(reg, h)
}

func (h *ProcurementServiceServer) RegisterGateway(
	ctx context.Context,
	mux *runtime.ServeMux,
	endpoint string,
	opts []grpc.DialOption,
) error {
	return procurementpb.RegisterProcurementServiceHandlerFromEndpoint(ctx, mux, endpoint, opts)
}

func (h *ProcurementServiceServer) Ping(ctx context.Context, _ *emptypb.Empty) (*procurementpb.PingResponse, error) {
	_ = ctx
	return &procurementpb.PingResponse{Status: "ok"}, nil
}
