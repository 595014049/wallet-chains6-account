package rpc

import (
	"context"
	"fmt"
	"net"
	"sync/atomic"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/ethereum/go-ethereum/log"

	"github.com/dapplink-baas/wallet-chain-account/chaindispatcher"
	"github.com/dapplink-baas/wallet-chain-account/config"
	"github.com/dapplink-baas/wallet-chain-account/protobuf/account"
)

const MaxReceivedMessageSize = 1024 * 1024 * 30000

type RpcService struct {
	conf *config.Config
	account.UnimplementedWalletAccountServiceServer
	stopped atomic.Bool
}

func (s *RpcService) Stop(ctx context.Context) error {
	s.stopped.Store(true)
	return nil
}

func (s *RpcService) Stopped() bool {
	return s.stopped.Load()
}

func NewRpcService(conf *config.Config) (*RpcService, error) {
	rpcService := &RpcService{
		conf: conf,
	}
	return rpcService, nil
}

func (s *RpcService) Start(ctx context.Context) error {
	go func(s *RpcService) {

		addr := fmt.Sprintf("%s:%s", s.conf.RpcServer.Host, s.conf.RpcServer.Port)

		log.Info("rpc sever config", "addr", addr)

		opt := grpc.MaxRecvMsgSize(MaxReceivedMessageSize)

		dispatcher, err := chaindispatcher.NewChainDispatcher(s.conf)
		if err != nil {
			log.Error("new chain dispatcher fail", "err", err)
			return
		}

		gs := grpc.NewServer(opt, grpc.ChainUnaryInterceptor(dispatcher.Interceptor))
		defer gs.GracefulStop()

		account.RegisterWalletAccountServiceServer(gs, dispatcher)

		listener, err := net.Listen("tcp", addr)
		if err != nil {
			log.Error("Could not start tcp listener. ")
			return
		}
		reflection.Register(gs)

		log.Info("Grpc info", "port", s.conf.RpcServer.Port, "address", listener.Addr())

		if err := gs.Serve(listener); err != nil {
			log.Error("Could not GRPC services")
		}
	}(s)
	return nil
}
