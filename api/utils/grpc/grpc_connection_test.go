package helper

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

// GRPCConnection must reach a plaintext server with the insecure transport
// credentials that replaced the deprecated grpc.WithInsecure.
func TestGRPCConnectionInsecureHealthCheck(t *testing.T) {
	lis, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	srv := grpc.NewServer()
	healthpb.RegisterHealthServer(srv, health.NewServer())
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	conn, err := GRPCConnection(lis.Addr().String())
	require.NoError(t, err)
	t.Cleanup(func() { CloseGRPCConnection(conn) })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	resp, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	require.NoError(t, err)
	assert.Equal(t, healthpb.HealthCheckResponse_SERVING, resp.GetStatus())
}

func TestGRPCConnectionEmptyURL(t *testing.T) {
	conn, err := GRPCConnection("")
	assert.Nil(t, conn)
	assert.EqualError(t, err, "server Url not passed")
}
