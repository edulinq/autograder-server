package email

import (
	"fmt"
	"net"
	"net/textproto"
	"reflect"
	"strings"
	"testing"

	"github.com/edulinq/autograder/internal/config"
	"github.com/edulinq/autograder/internal/util"
)

func TestSendEmailFullBase(test *testing.T) {
	ClearTestMessages()
	defer ClearTestMessages()

	message := &Message{
		MessageRecipients: MessageRecipients{
			To:  []string{"a@test.edulinq.org"},
			CC:  []string{"b@test.edulinq.org"},
			BCC: []string{"c@test.edulinq.org"},
		},
		MessageContent: MessageContent{
			Subject: "sub",
			Body:    "body",
			HTML:    false,
		},
	}

	err := SendFull(message.To, message.CC, message.BCC, message.Subject, message.Body, message.HTML)
	if err != nil {
		test.Fatalf("Failed to send email: '%v'.", err)
	}

	expected := []*Message{message}
	actual := GetTestMessages()

	if !reflect.DeepEqual(expected, GetTestMessages()) {
		test.Fatalf("Messages not as expected. Expected: '%s', Actual: '%s'.", util.MustToJSONIndent(expected), util.MustToJSONIndent(actual))
	}
}

// A scripted failure for the SMTP test server.
// An empty reply or a 421 reply will drop the connection.
type smtpFailure struct {
	command string
	reply   string
}

type smtpTestServer struct {
	listener net.Listener
	// Failures are used in order, each one is used once.
	failures []smtpFailure

	numConnections int
	numAttempts    int
	numMessages    int

	done chan bool
}

// Two emails are sent for each test case, and the failures are meant for the first one.
// The second email checks that a previous failure does not affect future messages.
// The expected counts include both emails.
func TestSendEmailRetry(test *testing.T) {
	testCases := []struct {
		failures            []smtpFailure
		expectedConnections int
		expectedAttempts    int
		expectedMessages    int
		errorSubstring      string
	}{
		// No Failures
		{nil, 1, 2, 2, ""},

		// Temporary Failures
		{[]smtpFailure{{"MAIL", "450 Too many emails."}}, 1, 3, 2, ""},
		{[]smtpFailure{{"RCPT", "450 Too many emails."}}, 1, 3, 2, ""},
		{[]smtpFailure{{"DATA", "451 Too many emails."}}, 1, 3, 2, ""},
		{[]smtpFailure{{".", "451 Too many emails."}}, 1, 3, 2, ""},

		// Temporary Failures That Close the Connection
		{[]smtpFailure{{"AUTH", "454 Too many logins."}}, 2, 2, 2, ""},
		{[]smtpFailure{{"MAIL", "421 Too many emails."}}, 2, 3, 2, ""},
		{[]smtpFailure{{"MAIL", ""}}, 2, 3, 2, ""},

		// Multiple Failures
		{[]smtpFailure{{"MAIL", "421 Too many emails."}, {"RCPT", "450 Too many emails."}}, 2, 4, 2, ""},

		// Out of Retries
		{
			[]smtpFailure{{"MAIL", "450 First."}, {"MAIL", "450 Second."}, {"MAIL", "450 Third."}},
			1, 4, 1, "Third.",
		},

		// Permanent Failures
		{[]smtpFailure{{"RCPT", "550 No such user."}}, 1, 2, 1, "No such user."},
		{[]smtpFailure{{".", "554 Message rejected."}}, 1, 2, 1, "Message rejected."},
	}

	for i, testCase := range testCases {
		server := mustStartSMTPTestServer(testCase.failures)
		err, nextErr := sendToTestServer(server)
		server.stop()

		if err != nil {
			if testCase.errorSubstring == "" {
				test.Errorf("Case %d: Failed to send email: '%v'.", i, err)
				continue
			} else if !strings.Contains(err.Error(), testCase.errorSubstring) {
				test.Errorf("Case %d: Did not get expected error output. Expected Substring: '%s', Actual Error: '%v'.",
					i, testCase.errorSubstring, err)
				continue
			}
		} else if testCase.errorSubstring != "" {
			test.Errorf("Case %d: Did not get expected error: '%s'.", i, testCase.errorSubstring)
			continue
		}

		// A failure should not impact later emails.
		if nextErr != nil {
			test.Errorf("Case %d: Failed to send the next email: '%v'.", i, nextErr)
			continue
		}

		if testCase.expectedConnections != server.numConnections {
			test.Errorf("Case %d: Unexpected number of connections. Expected: %d, Actual: %d.",
				i, testCase.expectedConnections, server.numConnections)
			continue
		}

		if testCase.expectedAttempts != server.numAttempts {
			test.Errorf("Case %d: Unexpected number of attempts. Expected: %d, Actual: %d.",
				i, testCase.expectedAttempts, server.numAttempts)
			continue
		}

		if testCase.expectedMessages != server.numMessages {
			test.Errorf("Case %d: Unexpected number of messages. Expected: %d, Actual: %d.",
				i, testCase.expectedMessages, server.numMessages)
			continue
		}
	}
}

// Send two emails to the test server, and then close the email system.
// Returns the error for each email.
func sendToTestServer(server *smtpTestServer) (error, error) {
	host, port, err := net.SplitHostPort(server.listener.Addr().String())
	if err != nil {
		return err, err
	}

	oldHost := config.EMAIL_HOST.Get()
	defer config.EMAIL_HOST.Set(oldHost)
	config.EMAIL_HOST.Set(host)

	oldPort := config.EMAIL_PORT.Get()
	defer config.EMAIL_PORT.Set(oldPort)
	config.EMAIL_PORT.Set(port)

	oldMinPeriod := config.EMAIL_MIN_PERIOD.Get()
	defer config.EMAIL_MIN_PERIOD.Set(oldMinPeriod)
	config.EMAIL_MIN_PERIOD.Set(0)

	oldMaxRetries := config.EMAIL_SMTP_MAX_RETRIES.Get()
	defer config.EMAIL_SMTP_MAX_RETRIES.Set(oldMaxRetries)
	config.EMAIL_SMTP_MAX_RETRIES.Set(2)

	oldRetryDelay := config.EMAIL_SMTP_RETRY_DELAY_MS.Get()
	defer config.EMAIL_SMTP_RETRY_DELAY_MS.Set(oldRetryDelay)
	config.EMAIL_SMTP_RETRY_DELAY_MS.Set(0)

	config.UNIT_TESTING_MODE.Set(false)
	defer config.UNIT_TESTING_MODE.Set(true)

	err = Send([]string{"a@test.edulinq.org"}, "sub", "body", false)
	nextErr := Send([]string{"b@test.edulinq.org"}, "sub", "body", false)

	Close()

	return err, nextErr
}

func mustStartSMTPTestServer(failures []smtpFailure) *smtpTestServer {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(fmt.Sprintf("Failed to start SMTP test server: '%v'.", err))
	}

	server := &smtpTestServer{
		listener: listener,
		failures: failures,
		done:     make(chan bool),
	}

	go server.run()

	return server
}

// Stop the server and wait for it to finish.
// The counts should only be read after the server is stopped.
func (this *smtpTestServer) stop() {
	this.listener.Close()
	<-this.done
}

func (this *smtpTestServer) run() {
	defer close(this.done)

	for {
		connection, err := this.listener.Accept()
		if err != nil {
			return
		}

		this.numConnections++
		this.handle(textproto.NewConn(connection))
	}
}

// Handle a single connection until it is closed.
func (this *smtpTestServer) handle(connection *textproto.Conn) {
	defer connection.Close()

	connection.PrintfLine("220 Ready.")

	inMessage := false

	for {
		line, err := connection.ReadLine()
		if err != nil {
			return
		}

		command, _, _ := strings.Cut(line, " ")

		if (command == "MAIL") && inMessage {
			connection.PrintfLine("503 Nested MAIL command.")
			continue
		}

		if command == "MAIL" {
			this.numAttempts++
			inMessage = true
		} else if (command == "RSET") || (command == "DATA") {
			inMessage = false
		}

		if !this.reply(connection, command, "250 OK.") {
			return
		}

		if command == "QUIT" {
			return
		}
	}
}

// Reply to a command, and return false if the connection should be dropped.
func (this *smtpTestServer) reply(connection *textproto.Conn, command string, defaultReply string) bool {
	if (len(this.failures) > 0) && (this.failures[0].command == command) {
		reply := this.failures[0].reply
		this.failures = this.failures[1:]

		if reply == "" {
			return false
		}

		connection.PrintfLine("%s", reply)
		return !strings.HasPrefix(reply, "421")
	}

	switch command {
	case "AUTH":
		connection.PrintfLine("235 OK.")
	case "QUIT":
		connection.PrintfLine("221 OK.")
	case "DATA":
		connection.PrintfLine("354 Send content.")

		_, err := connection.ReadDotLines()
		if err != nil {
			return false
		}

		numFailures := len(this.failures)
		keepConnection := this.reply(connection, ".", defaultReply)
		if numFailures == len(this.failures) {
			this.numMessages++
		}

		return keepConnection
	default:
		connection.PrintfLine("%s", defaultReply)
	}

	return true
}
