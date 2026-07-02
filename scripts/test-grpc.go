package main

import (
	"context"
	"fmt"
	"log"

	"backend-service/api/grpc/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	conn, err := grpc.Dial("localhost:9090", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewUserServiceClient(conn)

	// Test creating a user
	fmt.Println("Creating user via gRPC...")
	createResp, err := client.CreateUser(context.Background(), &pb.CreateUserRequest{
		Name:  "Jane Doe",
		Email: "jane.doe@example.com",
	})
	if err != nil {
		log.Fatalf("Failed to create user: %v", err)
	}
	fmt.Printf("Created user: %+v\n", createResp)

	// Test getting the user
	fmt.Println("\nGetting user via gRPC...")
	getResp, err := client.GetUser(context.Background(), &pb.GetUserRequest{
		Id: createResp.Id,
	})
	if err != nil {
		log.Fatalf("Failed to get user: %v", err)
	}
	fmt.Printf("Retrieved user: %+v\n", getResp)

	// Test updating the user
	fmt.Println("\nUpdating user via gRPC...")
	updateResp, err := client.UpdateUser(context.Background(), &pb.UpdateUserRequest{
		Id:    createResp.Id,
		Name:  "Jane Smith",
		Email: "jane.smith@example.com",
	})
	if err != nil {
		log.Fatalf("Failed to update user: %v", err)
	}
	fmt.Printf("Updated user: %+v\n", updateResp)

	// Test listing users
	fmt.Println("\nListing users via gRPC...")
	listResp, err := client.ListUsers(context.Background(), &pb.ListUsersRequest{
		Limit:  10,
		Offset: 0,
	})
	if err != nil {
		log.Fatalf("Failed to list users: %v", err)
	}
	fmt.Printf("Listed users: %+v\n", listResp)

	// Test deleting the user
	fmt.Println("\nDeleting user via gRPC...")
	_, err = client.DeleteUser(context.Background(), &pb.DeleteUserRequest{
		Id: createResp.Id,
	})
	if err != nil {
		log.Fatalf("Failed to delete user: %v", err)
	}
	fmt.Println("User deleted successfully")

	fmt.Println("\ngRPC tests completed!")
}
