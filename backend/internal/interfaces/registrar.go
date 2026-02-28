package interfaces

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
)

type Registrar interface {
	RegisterGRPC(reg grpc.ServiceRegistrar)
	RegisterGateway(ctx context.Context, mux *runtime.ServeMux, endpoint string, opts []grpc.DialOption) error
}

type HTTPRegistrar interface {
	RegisterHTTPRoutes(router *gin.Engine)
}
