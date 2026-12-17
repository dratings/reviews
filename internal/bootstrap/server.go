package bootstrap

import (
	"log"
	"net"
	"reviews/config"

	"google.golang.org/grpc"
)

func RunGrpcServer(cfg config.Config, register func(*grpc.Server)) error {
	lis, err := net.Listen("tcp", cfg.GrpcAddress())
	if err != nil {
		return err
	}

	srv := grpc.NewServer()
	if register != nil {
		register(srv)
	}

	log.Printf("GRPC сервер запущен на %s", lis.Addr())

	return srv.Serve(lis)
}
