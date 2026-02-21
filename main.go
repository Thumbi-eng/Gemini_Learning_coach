package main

import (
	"context"
	"log"
	"io"
	"time"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"glc/pb"
)

// server is used to implement WeatherService
type server struct {
	pb.UnimplementedWeatherServiceServer
}

// GetWeather implements the RPC method we defined in the proto
func (s *server) GetWeather(ctx context.Context, in *pb.WeatherRequest) (*pb.WeatherResponse, error) {
	log.Printf("Received request for city: %v", in.GetCity())
	// 1. Validate the input
	if in.GetCity() == "" {
		// use status error to return a proper gRPC status object
		return nil, status.Errorf(codes.InvalidArgument, "City name is required and cannot be empty")
	}
	// Logic for a "missing" city (example)
	if in.GetCity() == "Atlantis" {
		return nil, status.Errorf(codes.NotFound, "City '%s' not found", in.GetCity())
	}

	return &pb.WeatherResponse{
		Temperature: 25.0,
		Conditions:  "Sunny",
	}, nil
}

// the func logic for get alerts
func (s *server) GetAlerts(ctx context.Context, in *pb.GetAlertsRequest) (*pb.GetAlertsResponse, error) {
	log.Printf("Received request for alerts")
	return &pb.GetAlertsResponse{}, nil
}

func (s *server) StreamWeather(in *pb.WeatherRequest, stream pb.WeatherService_StreamWeatherServer) error {
	log.Printf("streaming weather for: %v", in.GetCity())
	for i := 0; i < 5; i++ { // stream 5 updates
		err := stream.Send(&pb.WeatherResponse{
			Temperature: 25.0 + float32(i), // simulate temperature changes
			Conditions:  "changing",
		})
		if err != nil {
			return err
		}
		time.Sleep(1 * time.Second) // simulate delay between updates
	}
	return nil
}

func main() {
    conn, err := grpc.Dial("localhost:50051", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("failed to dial: %v", err)
    }
    defer conn.Close()

    client := pb.NewWeatherServiceClient(conn)

    ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
    defer cancel()

    stream, err := client.StreamWeather(ctx, &pb.WeatherRequest{City: "London"})
    if err != nil {
        log.Fatalf("StreamWeather call failed: %v", err)
    }

    for {
        resp, err := stream.Recv()
        if err == io.EOF {
            // server closed the stream
            break
        }
        if err != nil {
            log.Fatalf("error receiving stream: %v", err)
        }
        fmt.Printf("Temp=%.1f, Conditions=%s\n", resp.GetTemperature(), resp.GetConditions())
    }
}