package main

import (
	"context"
	"database/pb"
	"database/store"
	"fmt"
	"log"
	"net"

	"google.golang.org/grpc"
)

type server struct {
    pb.UnimplementedDBNodeServer
    store *store.Store
}

func (s *server) Put(ctx context.Context,req *pb.PutRequest) (*pb.PutResponse, error) {
	go s.store.Put(req.Key, req.Value)
	fmt.Printf("Put key: %s, value: %s\n",req.Key,req.Value)
	return &pb.PutResponse{Success: true}, nil
}


func (s *server) Get(ctx context.Context,req *pb.GetRequest) (*pb.GetResponse, error) {
	if pair, present := s.store.Get(req.Key); present {
		fmt.Printf("Get key: %s, value: %s\n",pair.Key(),pair.Value())
		return &pb.GetResponse{Found: true,Value: pair.Value()}, nil
	}
		fmt.Printf("Data Not Found For key: %s\n",req.Key)
	return &pb.GetResponse{Found: false}, nil
}

func main() {
	lis , err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()

	pb.RegisterDBNodeServer(grpcServer,&server{store: store.NewStore()})

	fmt.Println("DB Node gRPC Server is running on port :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}