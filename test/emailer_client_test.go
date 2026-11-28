package dontforget_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/dontforget"
	"github.com/stretchr/testify/require"
)

func TestEmailerClientPostsTheEmailInTheBody(t *testing.T) {
	t.Run("sendsTheEmailToTheEmailerAsJSON", func(t *testing.T) {
		var gotPath string
		var gotEmail dontforget.EmailRequest
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			body, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(body, &gotEmail)
			w.WriteHeader(http.StatusNoContent)
		}))
		defer server.Close()
		client := dontforget.NewEmailerClient(server.URL)

		err := whenEmailIsSent(client, expectedEmail)

		require.NoError(t, err)
		require.Equal(t, "/Emailer/email", gotPath)
		require.Equal(t, expectedEmail, gotEmail)
	})

	t.Run("reportsAnEmailerThatRefusesTheEmail", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
		}))
		defer server.Close()

		err := whenEmailIsSent(dontforget.NewEmailerClient(server.URL), expectedEmail)

		require.ErrorContains(t, err, "400")
	})
}

func whenEmailIsSent(client dontforget.EmailSender, email dontforget.EmailRequest) error {
	return client.SendEmail(context.Background(), email)
}
