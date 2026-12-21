package grpc

import (
	"context"
	v1 "proto/common/v1"
	proto "proto/spot_instrument_service/v1"
	"spot_instrument_service/ports/inbound"

	"go.uber.org/zap"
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
	cursor, err := protoCursorToDomainCursor(req.Cursor)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.InvalidArgument, "could not parse UUID")
	}

	markets, cursor, err := s.marketHandler.ViewMarkets(cursor)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.Internal, "Internal Error")
	}

	protoMarkets := make([]*v1.Market, 0, len(markets))
	for _, market := range markets {
		protoMarkets = append(protoMarkets, domainMarketToProtoCursor(market))
	}

	return &proto.ViewMarketsResponse{
		Markets: protoMarkets,
		Cursor:  domainCursorToProtoCursor(cursor),
	}, nil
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
