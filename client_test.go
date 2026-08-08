package plainq_test

import (
	"context"
	"errors"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	plainq "github.com/marsolab/plainq-go-sdk"
	v1 "github.com/marsolab/plainq-go-sdk/v1"
)

type stubServer struct {
	v1.UnimplementedPlainQServiceServer
	sendFn    func(context.Context, *v1.SendRequest) (*v1.SendResponse, error)
	receiveFn func(context.Context, *v1.ReceiveRequest) (*v1.ReceiveResponse, error)
	deleteFn  func(context.Context, *v1.DeleteRequest) (*v1.DeleteResponse, error)
}

func (s *stubServer) Send(ctx context.Context, in *v1.SendRequest) (*v1.SendResponse, error) {
	if s.sendFn != nil {
		return s.sendFn(ctx, in)
	}
	return nil, status.Error(codes.Unimplemented, "Send")
}

func (s *stubServer) Receive(ctx context.Context, in *v1.ReceiveRequest) (*v1.ReceiveResponse, error) {
	if s.receiveFn != nil {
		return s.receiveFn(ctx, in)
	}
	return nil, status.Error(codes.Unimplemented, "Receive")
}

func (s *stubServer) Delete(ctx context.Context, in *v1.DeleteRequest) (*v1.DeleteResponse, error) {
	if s.deleteFn != nil {
		return s.deleteFn(ctx, in)
	}
	return nil, status.Error(codes.Unimplemented, "Delete")
}

func startTestServer(t *testing.T, srv v1.PlainQServiceServer) *bufconn.Listener {
	t.Helper()

	lis := bufconn.Listen(1 << 20)
	gs := grpc.NewServer()
	v1.RegisterPlainQServiceServer(gs, srv)

	go func() {
		if err := gs.Serve(lis); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			t.Logf("grpc serve: %v", err)
		}
	}()
	t.Cleanup(gs.Stop)

	return lis
}

func dialBuf(t *testing.T, lis *bufconn.Listener) *plainq.Client {
	t.Helper()

	client, err := plainq.New("passthrough:///bufnet",
		plainq.WithTransportCredentials(insecure.NewCredentials()),
		plainq.WithDialOptions(grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		})),
		plainq.WithUserAgent("plainq-go-sdk-test"),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() {
		_ = client.Close()
	})
	return client
}

func TestNewRequiresAddress(t *testing.T) {
	_, err := plainq.New("")
	if err == nil {
		t.Fatal("expected error for empty address")
	}
}

func TestSendReceiveDeleteRoundTrip(t *testing.T) {
	const queueID = "q-1"

	srv := &stubServer{
		sendFn: func(_ context.Context, in *v1.SendRequest) (*v1.SendResponse, error) {
			if in.GetQueueId() != queueID {
				t.Fatalf("queue id = %q, want %q", in.GetQueueId(), queueID)
			}
			if len(in.GetMessages()) != 1 || string(in.GetMessages()[0].GetBody()) != "hello" {
				t.Fatalf("unexpected messages: %#v", in.GetMessages())
			}
			return &v1.SendResponse{MessageIds: []string{"m-1"}}, nil
		},
		receiveFn: func(_ context.Context, in *v1.ReceiveRequest) (*v1.ReceiveResponse, error) {
			if in.GetQueueId() != queueID || in.GetBatchSize() != 10 {
				t.Fatalf("unexpected receive request: %#v", in)
			}
			return &v1.ReceiveResponse{Messages: []*v1.ReceiveMessage{
				{Id: "m-1", Body: []byte("hello")},
			}}, nil
		},
		deleteFn: func(_ context.Context, in *v1.DeleteRequest) (*v1.DeleteResponse, error) {
			if in.GetQueueId() != queueID || len(in.GetMessageIds()) != 1 || in.GetMessageIds()[0] != "m-1" {
				t.Fatalf("unexpected delete request: %#v", in)
			}
			return &v1.DeleteResponse{Successful: []string{"m-1"}}, nil
		},
	}

	client := dialBuf(t, startTestServer(t, srv))
	ctx := context.Background()

	sendResp, err := client.Send(ctx, &v1.SendRequest{
		QueueId:  queueID,
		Messages: []*v1.SendMessage{{Body: []byte("hello")}},
	})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}
	if len(sendResp.GetMessageIds()) != 1 || sendResp.GetMessageIds()[0] != "m-1" {
		t.Fatalf("Send response = %#v", sendResp)
	}

	recvResp, err := client.Receive(ctx, &v1.ReceiveRequest{QueueId: queueID, BatchSize: 10})
	if err != nil {
		t.Fatalf("Receive: %v", err)
	}
	if len(recvResp.GetMessages()) != 1 || recvResp.GetMessages()[0].GetId() != "m-1" {
		t.Fatalf("Receive response = %#v", recvResp)
	}

	delResp, err := client.Delete(ctx, &v1.DeleteRequest{QueueId: queueID, MessageIds: []string{"m-1"}})
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if len(delResp.GetSuccessful()) != 1 {
		t.Fatalf("Delete response = %#v", delResp)
	}
}

func TestRPCErrorIsWrapped(t *testing.T) {
	srv := &stubServer{
		sendFn: func(context.Context, *v1.SendRequest) (*v1.SendResponse, error) {
			return nil, status.Error(codes.NotFound, "queue missing")
		},
	}
	client := dialBuf(t, startTestServer(t, srv))

	_, err := client.Send(context.Background(), &v1.SendRequest{QueueId: "missing"})
	if err == nil {
		t.Fatal("expected error")
	}
	if status.Code(err) != codes.NotFound {
		t.Fatalf("status code = %v, want NotFound; err=%v", status.Code(err), err)
	}
}

func TestMarshalVTHelpers(t *testing.T) {
	msg := &v1.SendMessage{Body: []byte("vt")}
	raw, err := msg.MarshalVT()
	if err != nil {
		t.Fatalf("MarshalVT: %v", err)
	}

	out := &v1.SendMessage{}
	if err := out.UnmarshalVT(raw); err != nil {
		t.Fatalf("UnmarshalVT: %v", err)
	}
	if string(out.GetBody()) != "vt" {
		t.Fatalf("body = %q", out.GetBody())
	}
}

func TestCloseNilClient(t *testing.T) {
	var client *plainq.Client
	if err := client.Close(); err != nil {
		t.Fatalf("Close nil: %v", err)
	}
}

func TestServiceClientAndConn(t *testing.T) {
	client := dialBuf(t, startTestServer(t, &stubServer{}))
	if client.Conn() == nil {
		t.Fatal("Conn is nil")
	}
	if client.ServiceClient() == nil {
		t.Fatal("ServiceClient is nil")
	}

	_, err := client.ServiceClient().Send(context.Background(), &v1.SendRequest{})
	if status.Code(err) != codes.Unimplemented {
		t.Fatalf("direct client error = %v, want Unimplemented", err)
	}
}
