package system

import (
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
		},
		{
			UserEmail: "server-owner",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"server-user@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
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
		},
		{
			UserEmail: "server-admin",
			Recipients: model.ServerMessageRecipients{
				To: []model.ServerUserReference{"outside-email@test.edulinq.org"},
			},
			Content: email.MessageContent{
				Subject: "Subject",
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

		var responseContent EmailResponse
		util.MustJSONFromString(util.MustToJSON(response.Content), &responseContent)

		if (len(responseContent.To) + len(responseContent.CC) + len(responseContent.BCC)) == 0 {
			test.Errorf("Case %d: Email was sent without any recipients.", i)
			continue
		}

		testMessage := testMessages[0]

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
