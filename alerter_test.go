package alerter

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"sync/atomic"
	"testing"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func newResp(status int, body []byte) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(body)), Header: make(http.Header)}
}

func TestSendMessage(t *testing.T) {
	cases := map[string]struct {
		status  int
		wantErr bool
	}{
		"ok":        {status: 200, wantErr: false},
		"serverErr": {status: 500, wantErr: true},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rt := roundTripperFunc(func(req *http.Request) (*http.Response, error) { return newResp(tc.status, []byte("ok")), nil })
			am := &AlertManager{chatID: "c", client: &http.Client{Transport: rt}}

			err := am.sendMessage("u", "txt")
			if (err != nil) != tc.wantErr {
				t.Fatalf("unexpected error state: got err=%v, wantErr=%v", err, tc.wantErr)
			}
		})
	}
}

func TestNotifyAndOverflow(t *testing.T) {
	cases := map[string]struct {
		bufSize       int
		pushes        []string
		wantDelivered int32
	}{
		"no_overflow": {bufSize: 3, pushes: []string{"a", "b", "c"}, wantDelivered: 3},
		"overflow":    {bufSize: 1, pushes: []string{"a", "b"}, wantDelivered: 1},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var delivered int32
			rt := roundTripperFunc(func(req *http.Request) (*http.Response, error) {
				atomic.AddInt32(&delivered, 1)
				return newResp(200, []byte("ok")), nil
			})

			am := &AlertManager{chatID: "c", buffer: make(chan string, tc.bufSize), client: &http.Client{Transport: rt}}
			am.wg.Add(1)
			ctx, cancel := context.WithCancel(context.Background())
			am.cancel = cancel
			go am.runWorker(ctx)

			for _, p := range tc.pushes {
				am.Notify(p)
			}

			am.Stop()

			if got := atomic.LoadInt32(&delivered); got != tc.wantDelivered {
				t.Fatalf("delivered=%d, want=%d", got, tc.wantDelivered)
			}
		})
	}
}

// when the buffer is full. This is done with table-driven inputs.
