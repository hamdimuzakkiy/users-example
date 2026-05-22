package main

import (
	"context"
	"log"
	"net"
	"os/signal"
	"syscall"
	"time"

	"github.com/hamdimuzakkiy/users-example/internal/config"
	"github.com/hamdimuzakkiy/users-example/internal/database"
	"github.com/hamdimuzakkiy/users-example/internal/rpcjson"
	"github.com/hamdimuzakkiy/users-example/internal/user"
	"github.com/hamdimuzakkiy/users-example/pkg/userspb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.Open(ctx, cfg.DBDSN)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if cfg.AutoMigrate {
		migrateCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()
		if err := database.Migrate(migrateCtx, db); err != nil {
			log.Fatalf("migrate database: %v", err)
		}
	}

	encoding.RegisterCodec(rpcjson.Codec{})

	listener, err := net.Listen("tcp", cfg.GRPCAddr)
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	server := grpc.NewServer()
	userspb.RegisterUserServiceServer(server, user.NewService(user.NewRepository(db)))

	go func() {
		<-ctx.Done()
		server.GracefulStop()
	}()

	log.Printf("users gRPC service listening on %s", cfg.GRPCAddr)
	if err := server.Serve(listener); err != nil {
		log.Fatalf("serve: %v", err)
	}
}
