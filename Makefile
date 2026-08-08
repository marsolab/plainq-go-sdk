SCHEMA_COMMIT ?= b5dd7f62253e
VTPROTO_VERSION ?= v0.6.0
PROTOBUF_VERSION ?= v1.36.11

VTPROTO_ARCHIVE_URL = https://buf.build/gen/archive/plainq/schema/community/planetscale-vtprotobuf/$(VTPROTO_VERSION)-$(SCHEMA_COMMIT).1.zip
PROTOBUF_ARCHIVE_URL = https://buf.build/gen/archive/plainq/schema/protocolbuffers/go/$(PROTOBUF_VERSION)-$(SCHEMA_COMMIT).1.zip

.PHONY: schema test tidy example

# schema downloads generated Go stubs from the Buf Schema Registry archives.
schema:
	./scripts/fetch-schema.sh "$(VTPROTO_ARCHIVE_URL)" "$(PROTOBUF_ARCHIVE_URL)"

test:
	go test ./...

tidy:
	go mod tidy

example:
	go build -o /tmp/plainq-sdk-worker ./examples/worker
