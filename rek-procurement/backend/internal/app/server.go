package app

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/config"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/interfaces"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/internal/pkg/helpers"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/closer"
	"gitlabmephi.dcbars.ru/Tia019/tpks/backend/pkg/errs"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/encoding/protojson"
)

type Server struct {
	log           *zap.SugaredLogger
	cfg           *config.Config
	close         *closer.Closer
	app           *App
	grpcSrv       *grpc.Server
	httpSrv       *http.Server
	gwMux         *runtime.ServeMux
	grpcEndpoint  string
}

type ServerOpts struct {
	UnaryInts  []grpc.UnaryServerInterceptor
	StreamInts []grpc.StreamServerInterceptor
	EnableRef  bool
}

func NewServer(cfg *config.Config, log *zap.SugaredLogger, c *closer.Closer, opts ServerOpts, a *App) *Server {
	unaries := append([]grpc.UnaryServerInterceptor{}, a.Middlewares.Unary...)
	unaries = append(unaries, opts.UnaryInts...)
	unaries = helpers.FilterUnaryNil(unaries)

	streams := append([]grpc.StreamServerInterceptor{}, a.Middlewares.Stream...)
	streams = append(streams, opts.StreamInts...)
	streams = helpers.FilterStreamNil(streams)

	grpcOpts := []grpc.ServerOption{}
	if len(unaries) > 0 {
		grpcOpts = append(grpcOpts, grpc.ChainUnaryInterceptor(unaries...))
	}
	if len(streams) > 0 {
		grpcOpts = append(grpcOpts, grpc.ChainStreamInterceptor(streams...))
	}

	grpcSrv := grpc.NewServer(grpcOpts...)
	if opts.EnableRef {
		reflection.Register(grpcSrv)
	}

	gw := runtime.NewServeMux(
		runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
			MarshalOptions:   protojson.MarshalOptions{UseProtoNames: true},
			UnmarshalOptions: protojson.UnmarshalOptions{DiscardUnknown: true},
		}),
		runtime.WithIncomingHeaderMatcher(helpers.IncomingHeaderMatcher),
	)

	return &Server{
		log:          log,
		cfg:          cfg,
		close:        c,
		app:          a,
		grpcSrv:      grpcSrv,
		gwMux:        gw,
		grpcEndpoint: fmt.Sprintf("%s:%d", cfg.GRPCServer.Endpoint, cfg.GRPCServer.Port),
	}
}

func (s *Server) Run(ctx context.Context, handlers ...interfaces.Registrar) error {
	dial := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	for _, h := range handlers {
		h.RegisterGRPC(s.grpcSrv)
		if err := h.RegisterGateway(ctx, s.gwMux, s.grpcEndpoint, dial); err != nil {
			return errs.Wrap(err, errs.CodeInternalError, "register gateway")
		}
	}

	grp, ctx := errgroup.WithContext(ctx)

	grp.Go(func() error {
		addr := fmt.Sprintf(":%d", s.cfg.GRPCServer.Port)
		lis, err := net.Listen("tcp", addr)
		if err != nil {
			return errs.Wrap(err, errs.CodeInternalError, "grpc listen")
		}
		s.close.Add(func(ctx context.Context) error {
			s.log.Infow("Shutting down gRPC server")
			done := make(chan struct{})
			go func() { s.grpcSrv.GracefulStop(); close(done) }()
			select {
			case <-done:
				return nil
			case <-ctx.Done():
				s.grpcSrv.Stop()
				return ctx.Err()
			}
		})
		s.log.Infow("Starting gRPC server", "address", addr)
		return s.grpcSrv.Serve(lis)
	})

	router := s.setupRoutes(s.gwMux, handlers...)
	addr := fmt.Sprintf(":%d", s.cfg.Gateway.Port)
	s.httpSrv = &http.Server{Addr: addr, Handler: router}

	s.close.Add(func(ctx context.Context) error {
		s.log.Infow("Shutting down HTTP gateway", "address", addr)
		shCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		return s.httpSrv.Shutdown(shCtx)
	})

	grp.Go(func() error {
		s.log.Infow("Starting HTTP gateway", "address", addr)
		if err := s.httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return errs.Wrap(err, errs.CodeInternalError, "http gateway")
		}
		return nil
	})

	grp.Go(func() error {
		<-ctx.Done()
		shCtx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.GRPCServer.ShutdownTimeout)*time.Second)
		defer cancel()
		return s.close.Close(shCtx)
	})

	return grp.Wait()
}

func (s *Server) setupRoutes(gw http.Handler, handlers ...interfaces.Registrar) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())
	r.Use(cors.New(cors.Config{
		AllowOrigins:  []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods:  []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:  []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Admin-Token"},
		ExposeHeaders: []string{"Content-Length"},
	}))

	r.StaticFile("/swagger/spec/http/swagger.json", "./api/swagger/apidocs.swagger.json")
	r.GET("/swagger/http/*any", ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("/swagger/spec/http/swagger.json")))

	for _, h := range handlers {
		if hr, ok := h.(interfaces.HTTPRegistrar); ok {
			hr.RegisterHTTPRoutes(r)
		}
	}

	r.GET("/v1/*any", gin.WrapH(gw))
	r.POST("/v1/*any", gin.WrapH(gw))
	r.PUT("/v1/*any", gin.WrapH(gw))
	r.PATCH("/v1/*any", gin.WrapH(gw))
	r.DELETE("/v1/*any", gin.WrapH(gw))

	r.GET("/api/v1/*any", gin.WrapH(gw))
	r.POST("/api/v1/*any", gin.WrapH(gw))
	r.PUT("/api/v1/*any", gin.WrapH(gw))
	r.PATCH("/api/v1/*any", gin.WrapH(gw))
	r.DELETE("/api/v1/*any", gin.WrapH(gw))

	r.NoRoute(func(c *gin.Context) {
		c.String(http.StatusNotFound, "not found")
	})

	return r
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.close.Close(ctx)
}
