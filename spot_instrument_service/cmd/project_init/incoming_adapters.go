package projectinit

import (
	"net"
	proto_SIS "proto/spot_instrument_service/v1"
	incoming "spot_instrument_service/adapters/incoming/grpc"

	"google.golang.org/grpc"
)

func setupIncomingAdapters() error {

	serverAdapter := incoming.NewGRPCAdapter()
	// TODO read port from .env
	listener, err := net.Listen("tcp", ":8081")
	if err != nil {
		return err
	}

	server := grpc.NewServer()
	proto_SIS.RegisterSpotInstrumentServiceServer(server, serverAdapter)

	return server.Serve(listener)
}
