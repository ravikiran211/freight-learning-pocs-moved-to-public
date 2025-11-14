package server

import (
	"context"
	"log"
	"proto_example/config"
	"proto_example/models"
	pb "proto_example/pb/user_proto"
)

type UserServer struct {
	pb.UnimplementedUserServiceServer
}

func (s *UserServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	db := config.GetDB()
	user := models.User{Name: req.Name, Email: req.Email}
	_, err := db.Exec("INSERT INTO users (name, email) VALUES (?, ?)", user.Name, user.Email)
	if err != nil {
		log.Printf("DB Error: %v", err)
		return nil, err
	}
	return &pb.CreateUserResponse{Message: "User created successfully"}, nil
}

func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	db := config.GetDB()
	var user models.User
	err := db.QueryRow("SELECT id, name, email FROM users WHERE email = ?", req.Email).
		Scan(&user.ID, &user.Name, &user.Email)
	if err != nil {
		return nil, err
	}
	return &pb.GetUserResponse{
		User: &pb.User{Id: int64(user.ID), Name: user.Name, Email: user.Email},
	}, nil
}
