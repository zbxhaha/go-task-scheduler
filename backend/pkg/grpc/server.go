package grpc

import (
	"context"
	"log"
	"net"
	"google.golang.org/grpc"
	pb "task-scheduler/pkg/grpc/proto"
)

type server struct {
	pb.UnimplementedTaskServiceServer
}

func (s *server) ExecuteTask(ctx context.Context, req *pb.TaskRequest) (*pb.TaskResponse, error) {
	log.Printf("Executing task: %s", req.Command)
	// Execute command
	return &pb.TaskResponse{Result: "Executed"}, nil
}

func StartGRPCServer(port string) {
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	pb.RegisterTaskServiceServer(s, &server{})
	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}