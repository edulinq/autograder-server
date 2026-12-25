package system

import (
	"github.com/edulinq/autograder/internal/api/core"
	"github.com/edulinq/autograder/internal/db"
	"github.com/edulinq/autograder/internal/email"
	"github.com/edulinq/autograder/internal/model"
)

type EmailRequest struct {
	core.APIRequestUserContext
	core.MinServerRoleAdmin

	model.ServerMessageRecipients
	email.MessageContent

	DryRun bool `json:"dry-run"`
}

type EmailResponse struct {
	To  []string `json:"to"`
	CC  []string `json:"cc"`
	BCC []string `json:"bcc"`
}

// Send an email to server users.
func HandleEmail(request *EmailRequest) (*EmailResponse, *core.APIError) {
	if request.Subject == "" {
		return nil, core.NewBadRequestError("-700", request, "No email subject provided.")
	}

	courses, err := db.GetCourses()
	if err != nil {
		return nil, core.NewInternalError("-701", request, "Failed to get courses from database.").Err(err)
	}

	users, err := db.GetServerUsers()
	if err != nil {
		return nil, core.NewInternalError("-702", request, "Failed to get server users from database.").Err(err)
	}

	recipients, err := request.ServerMessageRecipients.ToMessageRecipients(courses, users)
	if err != nil {
		return nil, core.NewBadRequestError("-703", request, "Failed to parse email recipients.").Err(err)
	}

	if recipients.IsEmpty() {
		return nil, core.NewBadRequestError("-704", request, "No email recipients provided.")
	}

	if !request.DryRun {
		err = email.SendFull(recipients.To, recipients.CC, recipients.BCC, request.Subject, request.Body, request.HTML)
		if err != nil {
			return nil, core.NewInternalError("-705", request, "Failed to send email.").Err(err)
		}
	}

	response := EmailResponse{
		To:  recipients.To,
		CC:  recipients.CC,
		BCC: recipients.BCC,
	}

	return &response, nil
}
