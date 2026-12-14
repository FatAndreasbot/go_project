package grpc

import (
	"context"
	proto "proto/spot_instrument_service/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	proto.UnimplementedSpotInstrumentServiceServer
}

func NewGRPCAdapter() *Server {
	return &Server{}
}

func (s *Server) ViewMarkets(context.Context, *proto.ViewMarketsRequest) (*proto.ViewMarketsResponse, error) {
	//  TODO implement

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}

func (s *Server) CreateMarket(context.Context, *proto.CreateMarketRequest) (*proto.CreateMarketResponse, error) {
	//  TODO implement

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}

func (s *Server) DeleteMarket(context.Context, *proto.DeleteMarketRequest) (*emptypb.Empty, error) {
	//  TODO implement

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}

func (s *Server) UpdateMarket(context.Context, *proto.UpdateMarketRequest) (*emptypb.Empty, error) {
	//  TODO implement

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}

func (s *Server) GetAllMarkets(context.Context, *proto.GetAllMarketsRequest) (*proto.GetAllMarketsResponse, error) {
	//  TODO implement

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}

func (s *Server) GetMarket(context.Context, *proto.GetMarketRequest) (*proto.GetMarketResponse, error) {
	//  TODO implement

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}
