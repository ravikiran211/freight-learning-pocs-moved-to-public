package main

import (
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"proto_example/config"
	pb_carrier "proto_example/pb/carrier_proto"
	pb_user "proto_example/pb/user_proto"
	"proto_example/server"
)

func main() {
	config.Connect()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb_user.RegisterUserServiceServer(grpcServer, &server.UserServer{})
	pb_carrier.RegisterCarrierHistoryServiceServer(grpcServer, &server.CarrierServer{})

	// ✅ Enable reflection here
	reflection.Register(grpcServer)

	log.Println("🚀 gRPC server running on port 50051...")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
