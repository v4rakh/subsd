package satellite

import (
	"context"
	"net"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
	"varakh.de/subsd/internal/satellitepb"
)

// connect starts g on an in-memory listener and opens a stream registered as name.
func connect(t *testing.T, g *GRPCServer, name string) satellitepb.SatelliteService_ConnectClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	satellitepb.RegisterSatelliteServiceServer(srv, g)
	go srv.Serve(lis) //nolint:errcheck
	t.Cleanup(srv.Stop)

	cc, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return lis.DialContext(ctx) }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cc.Close() }) //nolint:errcheck,gosec

	stream, err := satellitepb.NewSatelliteServiceClient(cc).Connect(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	reg := &satellitepb.SatelliteMessage{Payload: &satellitepb.SatelliteMessage_Registration{
		Registration: &satellitepb.Registration{Name: name},
	}}
	if err := stream.Send(reg); err != nil {
		t.Fatal(err)
	}
	return stream
}

func TestConnect_HeartbeatTimeoutDropsStream(t *testing.T) {
	reg := NewRegistry()
	g := NewGRPCServer(reg, 50*time.Millisecond, 10*time.Millisecond, "", "", "")
	stream := connect(t, g, "silent")

	// The server must end the stream; Recv then fails instead of blocking.
	errCh := make(chan error, 1)
	go func() {
		for {
			if _, err := stream.Recv(); err != nil {
				errCh <- err
				return
			}
		}
	}()
	select {
	case <-errCh:
	case <-time.After(2 * time.Second):
		t.Fatal("stream still open after heartbeat timeout")
	}
	if len(reg.List()) != 0 {
		t.Errorf("satellite still registered: %+v", reg.List())
	}
}
