package nansen

import (
	"context"
	"net/http"
)

// ResponseMetadata contains a single HTTP attempt's status and a private copy
// of its response headers. Credit values preserve all provider decimal places;
// absent or unparseable headers leave the corresponding ExactNumber absent.
type ResponseMetadata struct {
	Method           string
	Path             string
	Attempt          int
	StatusCode       int
	RequestID        string
	CreditsCost      ExactNumber
	CreditsUsed      ExactNumber
	CreditsRemaining ExactNumber
	Warning          string
	Deprecation      string
	Sunset           string
	Link             string
	Headers          http.Header
}

type responseObserverKey struct{}

// WithResponseObserver attaches an optional callback to one request context.
// It runs synchronously once per HTTP response, including unsuccessful and
// retried attempts. No client-global "last response" state is retained.
// If a context is shared across goroutines, its callback must be concurrency-safe.
func WithResponseObserver(ctx context.Context, observer func(ResponseMetadata)) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	if observer == nil {
		return ctx
	}
	return context.WithValue(ctx, responseObserverKey{}, observer)
}

func responseCredit(headers http.Header, key string) ExactNumber {
	value, err := ExactNumberFromLexeme(headers.Get(key))
	if err != nil {
		return ExactNumber{}
	}
	return value
}

func notifyResponse(ctx context.Context, method, path string, attempt int, resp *http.Response) {
	observer, _ := ctx.Value(responseObserverKey{}).(func(ResponseMetadata))
	if observer == nil {
		return
	}
	h := resp.Header.Clone()
	observer(ResponseMetadata{
		Method: method, Path: path, Attempt: attempt, StatusCode: resp.StatusCode,
		RequestID: h.Get("X-Request-Id"), CreditsCost: responseCredit(h, "X-Nansen-Credits-Cost"),
		CreditsUsed: responseCredit(h, "X-Nansen-Credits-Used"), CreditsRemaining: responseCredit(h, "X-Nansen-Credits-Remaining"),
		Warning: h.Get("Warning"), Deprecation: h.Get("Deprecation"), Sunset: h.Get("Sunset"), Link: h.Get("Link"), Headers: h,
	})
}
