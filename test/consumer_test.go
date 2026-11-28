package dontforget_test

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"testing"
	"time"

	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/dontforget"
	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/mocks"
	"go.uber.org/mock/gomock"
)

func TestSuggestionProcessing(t *testing.T) {
	t.Run("messageIsProcessed", func(t *testing.T) {
		topic := givenUniqueTopic(t)
		emailed := make(chan dontforget.EmailRequest, 1)
		mailer := givenEmailerExpectingOneEmail(t, emailed)
		givenApplicationIsRunning(t, topic, mailer)

		whenMessageArrivesOnKafka(t, topic)

		thenEmailerIsCalled(t, emailed)
	})
}

func givenUniqueTopic(t *testing.T) string {
	t.Helper()
	raw := make([]byte, 4)
	if _, err := rand.Read(raw); err != nil {
		t.Fatal(err)
	}
	topic := topicBase + "-" + hex.EncodeToString(raw)
	createTopic(t, brokers, topic)
	return topic
}

func givenEmailerExpectingOneEmail(t *testing.T, emailed chan<- dontforget.EmailRequest) *mocks.MockEmailSender {
	t.Helper()
	mailer := mocks.NewMockEmailSender(gomock.NewController(t))
	mailer.EXPECT().SendEmail(gomock.Any(), expectedEmail).Times(1).DoAndReturn(
		func(_ context.Context, email dontforget.EmailRequest) error {
			emailed <- email
			return nil
		})
	return mailer
}

func givenApplicationIsRunning(t *testing.T, topic string, mailer dontforget.EmailSender) {
	t.Helper()
	app, err := dontforget.Start(context.Background(), dontforget.Config{
		Brokers:  brokers,
		Topic:    topic,
		Group:    consumerGroup,
		Registry: schemaRegistry(),
		Mailer:   mailer,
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
	produce(t, brokers, topic, value)
}

func thenEmailerIsCalled(t *testing.T, emailed <-chan dontforget.EmailRequest) {
	t.Helper()
	select {
	case <-emailed:
	case <-time.After(20 * time.Second):
		t.Fatal("the Emailer was not called for the suggestion")
	}
}
