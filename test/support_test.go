package dontforget_test

import (
	"github.com/deployagram/deployagram-go-dontforget-gotest-mockgen-franzgo-demo/dontforget"
)

// topicBase is the cross-org topic BookOverflow writes to. Deployagram's qualified name is
// ORG_...:SuppliedSuggestionsTopic, and "__COLON__" stands in for ":", which a Kafka topic name cannot contain.
const topicBase = "ORG_ctm_01m1j08sx96792d2tysabvyadp__COLON__SuppliedSuggestionsTopic"

// consumerGroup is the group the application joins.
const consumerGroup = "boot-dont-forget"

// sampleSuggestion is the message written to the topic, and expectedEmail is the email it must produce.
var sampleSuggestion = dontforget.SuggestionMessage{
	Email: "vitest@nodejs.com",
	Suggestion: dontforget.BookSuggestion{
		Name:    "Refactoring",
		Edition: "1st",
		Format:  "paperback",
		Authors: []string{"Fowler Martin", "Beck Kent"},
	},
}

var expectedEmail = dontforget.EmailRequest{
	Email:   "vitest@nodejs.com",
	Subject: "Don't forget to check this out!",
	Body:    "We think you've recently considered Refactoring (Fowler, Beck). The 1st edition is available in paperback!",
}
