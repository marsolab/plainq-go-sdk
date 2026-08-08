// Worker is a minimal PlainQ consumer: receive, handle, delete (ack).
package main

import (
	"context"
	"log"
	"os"
	"time"

	plainq "github.com/marsolab/plainq-go-sdk"
	v1 "github.com/marsolab/plainq-go-sdk/v1"
)

func main() {
	addr := envOr("PLAINQ_ADDR", "localhost:8080")
	queueID := os.Getenv("PLAINQ_QUEUE_ID")
	if queueID == "" {
		log.Fatal("PLAINQ_QUEUE_ID is required")
	}

	client, err := plainq.New(addr, plainq.WithUserAgent("plainq-go-sdk-example"))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	for {
		if err := tick(client, queueID); err != nil {
			log.Printf("tick: %v", err)
			time.Sleep(time.Second)
		}
	}
}

func tick(client *plainq.Client, queueID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	resp, err := client.Receive(ctx, &v1.ReceiveRequest{
		QueueId:         queueID,
		BatchSize:       10,
		WaitTimeSeconds: 5,
	})
	if err != nil {
		return err
	}
	if len(resp.GetMessages()) == 0 {
		return nil
	}

	acked := make([]string, 0, len(resp.GetMessages()))
	for _, msg := range resp.GetMessages() {
		log.Printf("handling %s (%d bytes)", msg.GetId(), len(msg.GetBody()))
		acked = append(acked, msg.GetId())
	}

	del, err := client.Delete(ctx, &v1.DeleteRequest{QueueId: queueID, MessageIds: acked})
	if err != nil {
		return err
	}
	for _, failure := range del.GetFailed() {
		log.Printf("ack failed for %s: %s", failure.GetMessageId(), failure.GetError())
	}
	return nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
