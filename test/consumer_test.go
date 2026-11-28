package dontforget_test

import (
	"context"
	deployagramgomock "github.com/deployagram/deployagram-go/gomock"
	"github.com/deployagram/deployagram-go/gotest"
	"testing"
	"time"

	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/dontforget"
	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/mocks"
	kafkafranzgo "github.com/deployagram/deployagram-go/kafka-franzgo"
	loggerclient "github.com/deployagram/deployagram-go/logger-client"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.uber.org/mock/gomock"
)

func TestSuggestionProcessing(t *testing.T) {
	t.Run("messageIsProcessed", func(t *testing.T) {
		suite := gotest.Setup(t, gotest.Config{Name: "SuggestionProcessingTest"})
		topic := givenUniqueTopic(t)
		emailed := make(chan dontforget.EmailRequest, 1)
		mailer := givenEmailerExpectingOneEmail(t, emailed)
		givenApplicationIsRunning(t, topic, mailer, suite.Logger)

		whenMessageArrivesOnKafka(t, topic)

		thenEmailerIsCalled(t, emailed)
	})
}

func givenUniqueTopic(t *testing.T) string {
	t.Helper()
	topic := topicBase
	createTopic(t, kafkaBrokers(), topic)
	return topic
}

func givenEmailerExpectingOneEmail(t *testing.T, emailed chan<- dontforget.EmailRequest) *mocks.MockEmailSender {
	t.Helper()
	recorder := deployagramgomock.NewRecorder(gotest.Environment().Logger, "DontForget")
	mailer := mocks.NewMockEmailSender(gomock.NewController(t))
	mailer.EXPECT().SendEmail(gomock.Any(), expectedEmail).Times(1).DoAndReturn(
		func(_ context.Context, email dontforget.EmailRequest) error {
			return recorder.Record(emailerCallee, "POST", email, func() error {
				emailed <- email
				return nil
			})
		})
	return mailer
}

// givenApplicationIsRunning starts the consumer with a Kafka hook, which reports each record it reads to the Collector.
func givenApplicationIsRunning(t *testing.T, topic string, mailer dontforget.EmailSender, logger *loggerclient.Client) {
	t.Helper()
	app, err := dontforget.Start(context.Background(), dontforget.Config{
		Brokers:  kafkaBrokers(),
		Topic:    topic,
		Group:    consumerGroup,
		Registry: schemaRegistry(),
		Mailer:   mailer,
		Hooks:    []kgo.Hook{kafkafranzgo.NewHook(logger, "DontForget")},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Stop)
}

func whenMessageArrivesOnKafka(t *testing.T, topic string) {
	t.Helper()
	value, err := schemaRegistry().Encode(context.Background(), schemaIDFor(t, topic), sampleSuggestion)
	if err != nil {
		t.Fatal(err)
	}
	produce(t, kafkaBrokers(), topic, value)
}

func thenEmailerIsCalled(t *testing.T, emailed <-chan dontforget.EmailRequest) {
	t.Helper()
	select {
	case <-emailed:
	case <-time.After(20 * time.Second):
		t.Fatal("the Emailer was not called for the suggestion")
	}
}

// emailerCallee is the Emailer as DontForget calls it. The Emailer belongs to another organisation, so its name is
// namespaced.
var emailerCallee = deployagramgomock.Callee{Name: "ORG_ctm_01m2zttafctbr81r36aem7z8qw:Emailer", Endpoint: "Emailer/email"}
