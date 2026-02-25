package openvpn

import (
	"errors"
	"testing"
	"time"
)

func TestStatusLifecycle(t *testing.T) {
	client := &VPNClient{
		status: make(chan VPNStatus, 5),
		errors: make(chan error, 5),
		logs:   make(chan string, 5),
	}

	client.sendStatus(StatusInitializing)
	client.sendStatus(StatusConnected)
	client.sendStatus(StatusDisconnected)

	statuses := []VPNStatus{}
collect:
	for {
		select {
		case s := <-client.StatusChan():
			statuses = append(statuses, s)
		case <-time.After(10 * time.Millisecond):
			break collect
		}
	}

	if len(statuses) != 3 {
		t.Errorf("expected 3 status updates, got %d", len(statuses))
	}
	if statuses[1] != StatusConnected {
		t.Errorf("expected StatusConnected as second status, got %s", statuses[1])
	}
}

func TestDetectLogError(t *testing.T) {
	cases := []struct {
		line string
		want error
	}{
		{"AUTH_FAILED", ErrInvalidCredentials},
		{"auth-failure detected", ErrInvalidCredentials},
		{"Connection refused", ErrConnectionFailed},
		{"Permission denied", ErrConnectionFailed},
		{"TLS Error occurred", ErrConnectionFailed},
		{"error parsing ca certificate", ErrConnectionFailed},
		{"Cannot load certificate file", ErrConnectionFailed},
		{"everything is fine", nil},
		{"", nil},
	}
	for _, tc := range cases {
		got := detectLogError(tc.line)
		if !errors.Is(got, tc.want) {
			t.Errorf("detectLogError(%q) = %v, want %v", tc.line, got, tc.want)
		}
	}
}

func TestDisconnectWhenNotRunning(t *testing.T) {
	client := &VPNClient{
		status: make(chan VPNStatus, 5),
		errors: make(chan error, 5),
		logs:   make(chan string, 5),
	}
	if err := client.Disconnect(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestStatusMethod(t *testing.T) {
	client := &VPNClient{
		status: make(chan VPNStatus, 5),
		errors: make(chan error, 5),
		logs:   make(chan string, 5),
	}
	client.sendStatus(StatusConnected)
	if got := client.Status(); got != StatusConnected {
		t.Errorf("expected %s, got %s", StatusConnected, got)
	}
}

func TestCleanupIdempotent(t *testing.T) {
	client := &VPNClient{
		status: make(chan VPNStatus, 5),
		errors: make(chan error, 5),
		logs:   make(chan string, 5),
	}
	client.cleanup()
	client.cleanup()
}

func TestSendAfterCleanupNoPanic(t *testing.T) {
	client := &VPNClient{
		status: make(chan VPNStatus, 5),
		errors: make(chan error, 5),
		logs:   make(chan string, 5),
	}
	client.cleanup()
	client.sendLog("should not panic")
	client.sendStatus(StatusDisconnected)
	client.sendError(errors.New("should not panic"))
}
