package main

import (
	"context"
	monitoring "database/monitor"
	"database/pb"
	"database/store"
	"fmt"
	"log"
	"net"
	"os"
	"time"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedDBNodeServer
	store *store.Store
}

// -------- gRPC Methods --------

func (s *server) Put(ctx context.Context, req *pb.PutRequest) (*pb.PutResponse, error) {
	start := time.Now()
	defer monitoring.RecordRequest("Put", start)

	go s.store.Put(req.Key, req.Value)
	log.Printf("Put key: %s, value: %s\n", req.Key, req.Value)
	return &pb.PutResponse{Success: true}, nil
}

func (s *server) Get(ctx context.Context, req *pb.GetRequest) (*pb.GetResponse, error) {
	start := time.Now()
	defer monitoring.RecordRequest("Get", start)

	if pair, present := s.store.Get(req.Key); present {
		log.Printf("Get key: %s, value: %s\n", pair.Key(), pair.Value())
		return &pb.GetResponse{Found: true, Value: pair.Value()}, nil
	}
	log.Printf("Data Not Found For key: %s\n", req.Key)
	return &pb.GetResponse{Found: false}, nil
}

func (s *server) Delete(ctx context.Context, req *pb.DeleteRequest) (*pb.DeleteResponse, error) {
	start := time.Now()
	defer monitoring.RecordRequest("Delete", start)

	if ok, err := s.store.Delete(req.Key); ok && err == nil {
		log.Printf("Deleted key: %s\n", req.Key)
		return &pb.DeleteResponse{Success: true}, nil
	}
	log.Printf("Data Not Found For key: %s\n", req.Key)
	return &pb.DeleteResponse{Success: false}, nil
}

// -------- Logging helper --------

func loggingOpenFile() (*os.File, error) {
	isLoggingOn, err := store.ReadKeyFromConfig("logs")
	if err != nil || isLoggingOn != "true" {
		return nil, nil
	}

	loggingFile, err := store.ReadKeyFromConfig("logfile")
	if err != nil || loggingFile == "" {
		loggingFile = "database.log"
	}
	return os.OpenFile(loggingFile, os.O_APPEND|os.O_WRONLY|os.O_RDWR|os.O_CREATE, 0644)
}

// -------- Main --------

func main() {
	// 1. Logging
	logFile, err := loggingOpenFile()
	if logFile != nil {
		defer logFile.Close()
		log.SetOutput(logFile)
	}

	// 2. Prometheus metrics
	monitoring.InitMetricsServer("2112")

	// 3. Start gRPC server
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterDBNodeServer(grpcServer, &server{store: store.NewStore()})

	log.Println("DB Node gRPC Server is running on port :50051")
	fmt.Println("DB Node gRPC Server is running on port :50051")

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
