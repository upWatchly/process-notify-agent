package sink

import (
	"bytes"
	"errors"
	log "github.com/sirupsen/logrus"
	"io"
	"net/http"
	"process-notify-agent/internal/watcher"
	"strings"
	"testing"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestTelegramDelivery(t *testing.T) {
	var output bytes.Buffer
	old := log.StandardLogger().Out
	log.SetOutput(&output)
	defer log.SetOutput(old)
	for _, tc := range []struct {
		status int
		body   string
		fail   bool
	}{
		{200, `{"ok":true}`, false}, {200, `{"ok":false}`, true}, {429, "", true}, {0, "", true},
	} {
		output.Reset()
		s := NewTelegramSink("secret-token", "123")
		s.cli.Transport = transport(func(r *http.Request) (*http.Response, error) {
			if r.PostFormValue("chat_id") != "123" || !strings.Contains(r.PostFormValue("text"), "web&amp;api") {
				t.Error("unexpected message")
			}
			if tc.status == 0 {
				return nil, errors.New("offline")
			}
			return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
		})
		s.Send(watcher.Event{Service: "web&api", Action: "start"})
		if strings.Contains(output.String(), "secret-token") || (output.Len() > 0) != tc.fail {
			t.Errorf("unexpected log for %d: %s", tc.status, output.String())
		}
	}
}
