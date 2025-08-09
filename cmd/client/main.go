package main

import (
	"context"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/saipulimdn/go-grpc/proto"
)

func main() {
	conn, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewUserServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	createResp, err := client.CreateUser(ctx, &pb.CreateUserRequest{
		Name:  "John Doe",
		Email: "john.doe@example.com",
	})
	if err != nil {
		log.Fatalf("could not create user: %v", err)
	}
	log.Printf("Created user: %+v", createResp.User)

	getResp, err := client.GetUser(ctx, &pb.GetUserRequest{
		Id: createResp.User.Id,
	})
	if err != nil {
		log.Fatalf("could not get user: %v", err)
	}
	log.Printf("Retrieved user: %+v", getResp.User)

	listResp, err := client.ListUsers(ctx, &pb.ListUsersRequest{
		Page:  1,
		Limit: 10,
	})
	if err != nil {
		log.Fatalf("could not list users: %v", err)
	}
	log.Printf("Listed users: %+v", listResp)
}
