package grpc

import (
	"context"
	proto "proto/spot_instrument_service/v1"
	"spot_instrument_service/ports/inbound"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	proto.UnimplementedSpotInstrumentServiceServer

	marketHandler inbound.ServiceRequestHandler
}

func NewGRPCAdapter(marketHandler inbound.ServiceRequestHandler) *Server {
	return &Server{
		marketHandler: marketHandler,
	}
}

func (s *Server) ViewMarkets(ctx context.Context, req *proto.ViewMarketsRequest) (*proto.ViewMarketsResponse, error) {

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}

func (s *Server) CreateMarket(ctx context.Context, req *proto.CreateMarketRequest) (*proto.CreateMarketResponse, error) {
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
