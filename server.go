package main

import (
	"context"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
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
	if in.GetCity() == "" {
		return nil, status.Errorf(codes.InvalidArgument, "City name is required and cannot be empty")
	}
	if in.GetCity() == "Atlantis" {
		return nil, status.Errorf(codes.NotFound, "City '%s' not found", in.GetCity())
	}

	return &pb.WeatherResponse{Temperature: 25.0, Conditions: "Sunny"}, nil
}

// GetAlerts returns alerts (placeholder)
func (s *server) GetAlerts(ctx context.Context, in *pb.GetAlertsRequest) (*pb.GetAlertsResponse, error) {
	log.Printf("Received request for alerts")
	return &pb.GetAlertsResponse{}, nil
}

// StreamWeather streams periodic weather updates
func (s *server) StreamWeather(in *pb.WeatherRequest, stream pb.WeatherService_StreamWeatherServer) error {
	log.Printf("streaming weather for: %v", in.GetCity())
	for i := 0; i < 5; i++ {
		err := stream.Send(&pb.WeatherResponse{
			Temperature: 25.0 + float32(i),
			Conditions:  "changing",
		})
		if err != nil {
			return err
		}
		time.Sleep(1 * time.Second)
	}
	return nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	reflection.Register(s)
	pb.RegisterWeatherServiceServer(s, &server{})

	log.Printf("Server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
