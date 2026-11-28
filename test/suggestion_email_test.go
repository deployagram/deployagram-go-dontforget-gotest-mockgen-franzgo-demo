package dontforget_test

import (
	"testing"

	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/dontforget"
	"github.com/stretchr/testify/require"
)

func TestEmailForBuildsTheEmail(t *testing.T) {
	t.Run("usesOnlyTheSurnamesOfTheAuthors", func(t *testing.T) {
		message := givenSuggestion()

		email := whenEmailIsBuilt(message)

		thenTheEmailIs(t, email, expectedEmail)
	})
}

func TestSurnamesTakesTheFirstWordOfEachAuthor(t *testing.T) {
	require.Equal(t, "Fowler, Beck", dontforget.Surnames([]string{"Fowler Martin", "Beck Kent"}))
}

func givenSuggestion() dontforget.SuggestionMessage {
	return sampleSuggestion
}

func whenEmailIsBuilt(message dontforget.SuggestionMessage) dontforget.EmailRequest {
	return dontforget.EmailFor(message)
}

func thenTheEmailIs(t *testing.T, actual, expected dontforget.EmailRequest) {
	t.Helper()
	require.Equal(t, expected, actual)
}
