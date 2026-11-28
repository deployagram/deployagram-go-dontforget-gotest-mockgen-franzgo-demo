# Deployagram Go Don't Forget Demo (gotest, mockgen, franz-go)

A Go consumer that reads book suggestions from a Kafka topic and emails each one to the Emailer. It is the Go
port of the Node.js Don't Forget demo. Its tests use the standard `testing` package and testify, a `mockgen`
double for the Emailer, and the franz-go Kafka client. Each test runs against a real Kafka broker and Confluent
Schema Registry in Docker.

## What it does

The application joins the consumer group `boot-dont-forget` and reads the topic from its first message. For each
message it:

1. decodes the Avro value with the Schema Registry (the schema is in `test/resources/dont_forget_message.avsc`);
2. builds an email whose body names the book and the authors' surnames;
3. sends it to the Emailer with `POST /Emailer/email`.

The topic is Deployagram's qualified name for the cross-org topic that BookOverflow writes to:
`ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic`. `__COLON__` stands in for `:`, which a Kafka
topic name cannot contain.

## Project layout

```
dontforget/           the application: the consumer, the email builder, the Emailer client
cmd/dontforget/       starts the consumer, from environment settings
internal/registry/    Avro encoding and decoding in the Confluent wire format
mocks/                the generated mock of the Emailer interface (mockgen)
test/
    main_test.go                  TestMain: starts the Collector and the Kafka stack
    consumer_test.go              service test: a message on Kafka produces one email
    emailer_client_test.go        tests for the HTTP client to the Emailer
    suggestion_email_test.go      tests for the email content
    kafka_support_test.go         creates topics and produces messages
    resources/dont_forget_message.avsc
```

## Git history

1. `Add failing tests for Don't Forget`: the tests, before any application code.
2. `Add the Don't Forget application; the tests pass`: the application, with a real Kafka stack in the tests but
   no Deployagram code.
3. The Deployagram commit: the consumer's Kafka hook reports each record, and the tests mark each test's end.

## Run the application

```bash
KAFKA_BROKERS=localhost:9092 SCHEMA_REGISTRY_URL=http://localhost:8081 EMAILER_BASE_URL=http://localhost:9001 \
  go run ./cmd/dontforget
```

## Build

```bash
GOWORK=off go build ./...
```

## Run the tests

The tests need Docker, the images `confluentinc/cp-kafka:7.6.1` and `confluentinc/cp-schema-registry:7.6.1`, and
a Deployagram Collector (started by the tests, or already running on `localhost:1152`). The licence files `.env`
and `.deployagram` are kept out of git. Copy them from the Node Don't Forget demo, which is the same application
and user. Licences expire, so check the date first.

```bash
set -a; source .env; set +a
go test ./... -v
```

The tests set the Collector to runtime configuration mode and point it at the test's broker and registry, so a
running Collector is reconfigured for the run.

## Regenerate the mock

```bash
go install go.uber.org/mock/mockgen@v0.6.0
mockgen -destination=mocks/email_sender_mock.go -package=mocks \
  github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/dontforget EmailSender
```

## Deployagram instrumentation

* `TestMain` calls `gotest.MainWith`. It starts the Kafka stack after the Collector and configures the Collector
  with `kafka-stack`. `NoProxy` is set, because the Emailer is a mock and no HTTP traffic goes through the Proxy.
* The consumer is given `kafka-franzgo`'s hook. The hook reports each record when franz-go hands it to the
  application, before the handler runs, and each acknowledged produce.
* `gotest.Setup` marks the test's end as `SuggestionProcessingTest.messageIsProcessed`.

## Known limits

* The `deployagram-go` packages are pinned to their published versions, so this repository can be checked out alone.
* The Emailer is a `mockgen` mock, so the calls to it are not recorded as HTTP traffic on the diagram. Only the
  Kafka consumption is.
* The Proxy is not started for this demo. The Collector's runtime configuration is changed for the run.
* The Proxy's licence output is not shown here, because this demo has no Proxy. The Kafka and registry containers
  print their own logs only when a test fails.

## License Files

You will need to obtain a license to be able to use Deployagram. This can be done through the deployagram.com site.
