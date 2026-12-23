package grpc

import (
	"context"
	v1 "proto/common/v1"
	proto "proto/spot_instrument_service/v1"
	"spot_instrument_service/domain/domainerrors"
	"spot_instrument_service/ports/inbound"

	"github.com/google/uuid"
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
		return nil, status.Error(codes.InvalidArgument, domainerrors.UUIDParsingError.Error())
	}

	markets, cursor, err := s.marketHandler.ViewMarkets(ctx, cursor)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.Internal, "internal Error")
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

	newMarketName := req.GetName()
	newMarketPermissionID, err := uuid.Parse(req.GetPermissionid())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, domainerrors.UUIDParsingError.Error())
	}

	err = s.marketHandler.Createmarket(ctx, newMarketName, newMarketPermissionID)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.Internal, "internal error")
	}

	return nil, status.Error(codes.Unimplemented, "method is not implemented")
}

func (s *Server) DeleteMarket(ctx context.Context, req *proto.DeleteMarketRequest) (*emptypb.Empty, error) {

	toDeleteMarketID, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, domainerrors.UUIDParsingError.Error())
	}

	err = s.marketHandler.DeleteMarket(ctx, toDeleteMarketID)
	if err != nil {
		zap.L().Error(err.Error())
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &emptypb.Empty{}, nil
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
