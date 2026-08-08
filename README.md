# plainq-go-sdk

Go SDK for [PlainQ](https://github.com/marsolab/plainq), a simple message queue
service. The client speaks gRPC and vendors generated stubs from the
[Buf Schema Registry](https://buf.build/plainq/schema) using the
`community/planetscale-vtprotobuf` plugin for fast marshaling.

## Install

```bash
go get github.com/marsolab/plainq-go-sdk
```

Requires **Go 1.26.4+**.

## Quick start

```go
package main

import (
	"context"
	"log"

	plainq "github.com/marsolab/plainq-go-sdk"
	v1 "github.com/marsolab/plainq-go-sdk/v1"
)

func main() {
	client, err := plainq.New("localhost:8080")
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	ctx := context.Background()

	created, err := client.CreateQueue(ctx, &v1.CreateQueueRequest{QueueName: "demo"})
	if err != nil {
		log.Fatal(err)
	}

	if _, err := client.Send(ctx, &v1.SendRequest{
		QueueId: created.GetQueueId(),
		Messages: []*v1.SendMessage{
			{Body: []byte(`{"hello":"plainq"}`)},
		},
	}); err != nil {
		log.Fatal(err)
	}

	recv, err := client.Receive(ctx, &v1.ReceiveRequest{
		QueueId:   created.GetQueueId(),
		BatchSize: 10,
	})
	if err != nil {
		log.Fatal(err)
	}

	ids := make([]string, 0, len(recv.GetMessages()))
	for _, msg := range recv.GetMessages() {
		log.Printf("got %s: %s", msg.GetId(), msg.GetBody())
		ids = append(ids, msg.GetId())
	}

	if len(ids) > 0 {
		if _, err := client.Delete(ctx, &v1.DeleteRequest{
			QueueId:    created.GetQueueId(),
			MessageIds: ids,
		}); err != nil {
			log.Fatal(err)
		}
	}
}
```

## Options

```go
client, err := plainq.New("localhost:8080",
	plainq.WithUserAgent("my-service/1.0"),
	plainq.WithUnaryInterceptor(myInterceptor),
	plainq.WithTransportCredentials(insecure.NewCredentials()), // default
	plainq.WithVTProtobufCodec(true),                           // default
)
```

Use `WithTransportCredentials` with TLS credentials when the server expects
encrypted transport. The default is plaintext, matching the PlainQ gRPC port on
a trusted network.

## Generated API

Protobuf messages and the gRPC service live in
[`github.com/marsolab/plainq-go-sdk/v1`](./v1). They are produced from:

| Plugin | Archive |
|--------|---------|
| `community/planetscale-vtprotobuf` | `https://buf.build/gen/archive/plainq/schema/community/planetscale-vtprotobuf/v0.6.0-b5dd7f62253e.1.zip` |
| `protocolbuffers/go` | companion archive for the same schema commit |

Refresh vendored stubs:

```bash
make schema
```

## API surface

`plainq.Client` wraps every `PlainQService` RPC:

- Queues: `ListQueues`, `DescribeQueue`, `CreateQueue`, `PurgeQueue`, `DeleteQueue`
- Messages: `Send`, `Receive`, `Delete`
- Topics: `ListTopics`, `CreateTopic`, `DeleteTopic`, `Subscribe`, `Unsubscribe`, `Publish`

Schema docs: <https://buf.build/plainq/schema/docs/main:v1>

## Example worker

```bash
export PLAINQ_ADDR=localhost:8080
export PLAINQ_QUEUE_ID=<queue-id>
go run ./examples/worker
```

## License

[MIT](LICENSE)
