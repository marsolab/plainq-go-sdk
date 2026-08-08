package plainq

import (
	"context"
	"fmt"
	"sync"

	vtgrpc "github.com/planetscale/vtprotobuf/codec/grpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/encoding"

	v1 "github.com/marsolab/plainq-go-sdk/v1"
)

var registerCodecOnce sync.Once

// Client is a gRPC client for a PlainQ server.
//
// It is safe for concurrent use. Call Close when the client is no longer needed.
type Client struct {
	conn   *grpc.ClientConn
	client v1.PlainQServiceClient
}

// New dials addr and returns a Client. By default the connection uses plaintext
// credentials and the vtprotobuf gRPC codec for faster marshaling.
//
// addr is a gRPC target such as "localhost:8080" or "dns:///plainq.example:8080".
func New(addr string, options ...Option) (*Client, error) {
	if addr == "" {
		return nil, fmt.Errorf("plainq: address is required")
	}

	opts := defaultOptions()
	for _, option := range options {
		option(&opts)
	}

	if opts.registerVTCodec {
		registerCodecOnce.Do(func() {
			encoding.RegisterCodec(vtgrpc.Codec{})
		})
	}

	dialOpts := []grpc.DialOption{
		grpc.WithTransportCredentials(opts.credentials),
		grpc.WithChainUnaryInterceptor(opts.interceptors...),
	}
	if opts.userAgent != "" {
		dialOpts = append(dialOpts, grpc.WithUserAgent(opts.userAgent))
	}
	dialOpts = append(dialOpts, opts.dialOptions...)

	conn, err := grpc.NewClient(addr, dialOpts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: connect to %q: %w", addr, err)
	}

	return &Client{
		conn:   conn,
		client: v1.NewPlainQServiceClient(conn),
	}, nil
}

// Conn returns the underlying gRPC connection.
func (c *Client) Conn() *grpc.ClientConn {
	return c.conn
}

// ServiceClient returns the generated PlainQServiceClient.
func (c *Client) ServiceClient() v1.PlainQServiceClient {
	return c.client
}

// Close releases resources associated with the client.
func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("plainq: close connection: %w", err)
	}
	return nil
}

// ListQueues lists queues on the server.
func (c *Client) ListQueues(ctx context.Context, in *v1.ListQueuesRequest, opts ...grpc.CallOption) (*v1.ListQueuesResponse, error) {
	resp, err := c.client.ListQueues(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: list queues: %w", err)
	}
	return resp, nil
}

// DescribeQueue returns information about a queue.
func (c *Client) DescribeQueue(ctx context.Context, in *v1.DescribeQueueRequest, opts ...grpc.CallOption) (*v1.DescribeQueueResponse, error) {
	resp, err := c.client.DescribeQueue(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: describe queue: %w", err)
	}
	return resp, nil
}

// CreateQueue creates a queue.
func (c *Client) CreateQueue(ctx context.Context, in *v1.CreateQueueRequest, opts ...grpc.CallOption) (*v1.CreateQueueResponse, error) {
	resp, err := c.client.CreateQueue(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: create queue: %w", err)
	}
	return resp, nil
}

// PurgeQueue deletes all messages from a queue.
func (c *Client) PurgeQueue(ctx context.Context, in *v1.PurgeQueueRequest, opts ...grpc.CallOption) (*v1.PurgeQueueResponse, error) {
	resp, err := c.client.PurgeQueue(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: purge queue: %w", err)
	}
	return resp, nil
}

// DeleteQueue deletes a queue.
func (c *Client) DeleteQueue(ctx context.Context, in *v1.DeleteQueueRequest, opts ...grpc.CallOption) (*v1.DeleteQueueResponse, error) {
	resp, err := c.client.DeleteQueue(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: delete queue: %w", err)
	}
	return resp, nil
}

// Send enqueues messages on a queue.
func (c *Client) Send(ctx context.Context, in *v1.SendRequest, opts ...grpc.CallOption) (*v1.SendResponse, error) {
	resp, err := c.client.Send(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: send messages: %w", err)
	}
	return resp, nil
}

// Receive dequeues messages from a queue.
func (c *Client) Receive(ctx context.Context, in *v1.ReceiveRequest, opts ...grpc.CallOption) (*v1.ReceiveResponse, error) {
	resp, err := c.client.Receive(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: receive messages: %w", err)
	}
	return resp, nil
}

// Delete acknowledges and removes messages from a queue.
func (c *Client) Delete(ctx context.Context, in *v1.DeleteRequest, opts ...grpc.CallOption) (*v1.DeleteResponse, error) {
	resp, err := c.client.Delete(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: delete messages: %w", err)
	}
	return resp, nil
}

// ListTopics lists topics and their subscriptions.
func (c *Client) ListTopics(ctx context.Context, in *v1.ListTopicsRequest, opts ...grpc.CallOption) (*v1.ListTopicsResponse, error) {
	resp, err := c.client.ListTopics(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: list topics: %w", err)
	}
	return resp, nil
}

// CreateTopic creates a topic.
func (c *Client) CreateTopic(ctx context.Context, in *v1.CreateTopicRequest, opts ...grpc.CallOption) (*v1.CreateTopicResponse, error) {
	resp, err := c.client.CreateTopic(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: create topic: %w", err)
	}
	return resp, nil
}

// DeleteTopic deletes a topic and its subscriptions.
func (c *Client) DeleteTopic(ctx context.Context, in *v1.DeleteTopicRequest, opts ...grpc.CallOption) (*v1.DeleteTopicResponse, error) {
	resp, err := c.client.DeleteTopic(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: delete topic: %w", err)
	}
	return resp, nil
}

// Subscribe binds a queue to a topic so published messages fan out to that queue.
func (c *Client) Subscribe(ctx context.Context, in *v1.SubscribeRequest, opts ...grpc.CallOption) (*v1.SubscribeResponse, error) {
	resp, err := c.client.Subscribe(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: subscribe: %w", err)
	}
	return resp, nil
}

// Unsubscribe removes a topic subscription.
func (c *Client) Unsubscribe(ctx context.Context, in *v1.UnsubscribeRequest, opts ...grpc.CallOption) (*v1.UnsubscribeResponse, error) {
	resp, err := c.client.Unsubscribe(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: unsubscribe: %w", err)
	}
	return resp, nil
}

// Publish publishes messages to a topic, fanning them out to subscribed queues.
func (c *Client) Publish(ctx context.Context, in *v1.PublishRequest, opts ...grpc.CallOption) (*v1.PublishResponse, error) {
	resp, err := c.client.Publish(ctx, in, opts...)
	if err != nil {
		return nil, fmt.Errorf("plainq: publish messages: %w", err)
	}
	return resp, nil
}
