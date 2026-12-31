package system

import (
	"reflect"
	"testing"

	"github.com/edulinq/autograder/internal/api/core"
	"github.com/edulinq/autograder/internal/email"
	"github.com/edulinq/autograder/internal/model"
	"github.com/edulinq/autograder/internal/util"
)

func TestEmail(test *testing.T) {
	defer email.ClearTestMessages()

	testCases := []struct {
		UserEmail  string
		Recipients model.ServerMessageRecipients
		Content    email.MessageContent
		Expected   email.MessageRecipients
		Locator    string
		DryRun     bool
	}{
		// Valid Permissions
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Expected: email.MessageRecipients{
				To:  []string{"server-user@test.edulinq.org"},
				CC:  []string{},
				BCC: []string{},
			},
		},
		{
			UserEmail: "server-owner",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Expected: email.MessageRecipients{
				To:  []string{"server-user@test.edulinq.org"},
				CC:  []string{},
				BCC: []string{},
			},
		},

		// References
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"user"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Expected: email.MessageRecipients{
				To: []string{
					"course-admin@test.edulinq.org",
					"course-grader@test.edulinq.org",
					"course-other@test.edulinq.org",
					"course-owner@test.edulinq.org",
					"course-student@test.edulinq.org",
					"extra-course-student-1@test.edulinq.org",
					"extra-course-student-2@test.edulinq.org",
					"extra-course-student-3@test.edulinq.org",
					"extra-course-student-4@test.edulinq.org",
					"server-user@test.edulinq.org",
				},
				CC:  []string{},
				BCC: []string{},
			},
		},

		// Outside Email Addresses
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"outside-email@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Expected: email.MessageRecipients{
				To:  []string{"outside-email@test.edulinq.org"},
				CC:  []string{},
				BCC: []string{},
			},
		},

		// CC
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				CC: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Expected: email.MessageRecipients{
				To:  []string{},
				CC:  []string{"server-user@test.edulinq.org"},
				BCC: []string{},
			},
		},

		// BCC
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				BCC: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Expected: email.MessageRecipients{
				To:  []string{},
				CC:  []string{},
				BCC: []string{"server-user@test.edulinq.org"},
			},
		},

		// Body
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
				Body:    "Body",
			},
			Expected: email.MessageRecipients{
				To:  []string{"server-user@test.edulinq.org"},
				CC:  []string{},
				BCC: []string{},
			},
		},

		// HTML
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
				HTML:    true,
			},
			Expected: email.MessageRecipients{
				To:  []string{"server-user@test.edulinq.org"},
				CC:  []string{},
				BCC: []string{},
			},
		},

		// Dry Run
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Expected: email.MessageRecipients{
				To:  []string{"server-user@test.edulinq.org"},
				CC:  []string{},
				BCC: []string{},
			},
			DryRun: true,
		},

		// Invalid Permissions
		{
			UserEmail: "server-creator",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Locator: "-041",
		},
		{
			UserEmail: "server-user",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Locator: "-041",
		},

		// No Subject
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Locator: "-700",
		},

		// User Errors
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"ZZZ"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Locator: "-703",
		},

		// No Recipients
		{
			UserEmail: "server-admin",
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Locator: "-704",
		},

		// No recipients after resolving email addresses.
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org", "-server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Locator: "-704",
		},
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"*", "-*"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
			},
			Locator: "-704",
		},
	}

	for i, testCase := range testCases {
		email.ClearTestMessages()

		var fields map[string]any
		util.MustJSONFromString(util.MustToJSON(testCase.Recipients), &fields)
		fields["subject"] = testCase.Content.Subject
		fields["body"] = testCase.Content.Body
		fields["html"] = testCase.Content.HTML
		fields["dry-run"] = testCase.DryRun

		response := core.SendTestAPIRequestFull(test, "system/email", fields, nil, testCase.UserEmail)
		if !response.Success {
			if testCase.Locator != response.Locator {
				test.Errorf("Case %d: Incorrect error returned. Expected: '%s', Actual: '%s'.",
					i, testCase.Locator, response.Locator)
			}

			continue
		}

		if testCase.Locator != "" {
			test.Errorf("Case %d: Did not get an expected error. Expected: '%s'", i, testCase.Locator)
			continue
		}

		var responseContent EmailResponse
		util.MustJSONFromString(util.MustToJSON(response.Content), &responseContent)

		actualRecipients := email.MessageRecipients{
			To:  responseContent.To,
			CC:  responseContent.CC,
			BCC: responseContent.BCC,
		}

		if !reflect.DeepEqual(testCase.Expected, actualRecipients) {
			test.Errorf("Case %d: Unexpected response recipients. Expected: '%s', Actual: '%s'.",
				i, util.MustToJSON(testCase.Expected), util.MustToJSON(responseContent))
			continue
		}

		testMessages := email.GetTestMessages()

		if testCase.DryRun {
			if len(testMessages) != 0 {
				test.Errorf("Case %d: Unexpected emails sent. Expected: '0 emails', Actual: '%d emails'.", i, len(testMessages))
			}

			continue
		}

		if len(testMessages) != 1 {
			test.Errorf("Case %d: Unexpected number of emails sent. Expected: '1 email', Actual: '%d emails'.", i, len(testMessages))
			continue
		}

		testMessage := testMessages[0]

		if !reflect.DeepEqual(testCase.Expected, testMessage.MessageRecipients) {
			test.Errorf("Case %d: Unexpected message recipients. Expected: '%s', Actual: '%s'.",
				i, util.MustToJSON(testCase.Expected), util.MustToJSON(testMessage.MessageRecipients))
			continue
		}

		if testCase.Content.Body != testMessage.Body {
			test.Errorf("Case %d: Unexpected body content. Expected: '%s', Actual: '%s'.", i, testCase.Content.Body, testMessage.Body)
			continue
		}

		if testCase.Content.HTML != testMessage.HTML {
			test.Errorf("Case %d: Unexpected HTML value. Expected: '%t', Actual: '%t'.", i, testCase.Content.HTML, testMessage.HTML)
			continue
		}
	}
}
