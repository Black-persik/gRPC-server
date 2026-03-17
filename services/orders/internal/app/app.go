package app

import (
	pb "LyceumGo/pkg/api/test"
	"LyceumGo/pkg/closer"
	"LyceumGo/pkg/config"
	"LyceumGo/pkg/logger"
	"LyceumGo/pkg/migrator"
	"LyceumGo/pkg/postgres"
	"LyceumGo/services/orders/internal/api/order"
	"LyceumGo/services/orders/internal/migrations"
	"LyceumGo/services/orders/internal/repository"
	"LyceumGo/services/orders/internal/service"
	"context"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/reflection"
)

type App struct {
	grpcServer *grpc.Server
	port       string
	closer     *closer.Closer
}

func NewApp(log *logger.Logger, ctx context.Context) (*App, error) {

	port := config.Get("GRPC_PORT", "50051")

	dsn := config.Get("DATABASE_URL", "postgres://postgres:postgres@localhost/postgres")

	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("NewApp(): Error connecting to database: %v", err)
	}
	defer pool.Close()

	sqlDb := stdlib.OpenDBFromPool(pool)

	m, err := migrator.EmbedMigrations(sqlDb, migrations.FS, ".")
	if err != nil {
		return nil, fmt.Errorf("NewApp(): Error creating migrations: %v", err)
	}
	if err := m.Up(); err != nil {
		return nil, fmt.Errorf("NewApp(): Error creating migrations in Up(): %v", err)
	}
	cls := closer.NewCloser(log)
	//repo слой

	repo := repository.NewDatabase(sqlDb)

	// service layer
	orderService := service.NewOrderService(repo)

	//handlers layer
	orderHandler := order.NewHandler(orderService)

	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(LoggingInterceptor(log)),
	)

	reflection.Register(grpcServer)

	pb.RegisterOrderServiceServer(grpcServer, orderHandler)

	return &App{grpcServer, port, cls}, nil

}

func (app *App) RestAPI_proxy(ctx context.Context) {
	mux := runtime.NewServeMux()
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	err := pb.RegisterOrderServiceHandlerFromEndpoint(ctx, mux, "localhost:"+app.port, opts)
	if err != nil {
		log.Fatal("Failed to start server for REST proxy func:", zap.Error(err))
	}
	app.closer.Add("grpcServerStop", func(_ context.Context) error {
		app.grpcServer.GracefulStop()
		return nil
	})
	err1 := http.ListenAndServe(":20021", mux)

	if err1 != nil {
		log.Fatal("Failed to start server for REST proxy func:", zap.Error(err))
	}

}

func (app *App) Run() error {
	lis, err := net.Listen("tcp", ":"+app.port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
		return err
	}
	app.closer.Add("grpcServerStop", func(_ context.Context) error {
		app.grpcServer.GracefulStop()
		return nil
	})
	err = app.grpcServer.Serve(lis)

	if err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
	return app.grpcServer.Serve(lis)
}
func (app *App) Close(ctx context.Context) error {
	err := app.closer.Close(ctx)
	if err != nil {
		return fmt.Errorf("app - Close() close failed: %v", zap.Error(err))
	}
	return nil
}
