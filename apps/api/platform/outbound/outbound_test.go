package outbound_test

import (
	"altune/api/platform/outbound"
	"testing"
)

func TestNew_RefusesAMissingRetryRecorder(t *testing.T) {
	transport, err := outbound.New(outbound.Deps{})

	if err == nil || transport != nil {
		t.Fatalf("New without OnRetry = (%v, %v), want no transport and an error", transport, err)
	}
}

func TestNew_GivesATransportThatRetriesSoAClientStatesRetryByTransport(t *testing.T) {
	transport, err := outbound.New(outbound.Deps{OnRetry: func(string) {}})
	if err != nil {
		t.Fatal(err)
	}

	if !outbound.TransportRetries(transport) {
		t.Fatal("the live transport does not report that it retries, so a client over it could add a second retry layer")
	}
	if _, err := outbound.NewClient("probe", outbound.Policy{Timeout: 1, Retry: outbound.RetryNone, Breaker: outbound.BreakerNone}, transport); err == nil {
		t.Fatal("a RetryNone client over the live transport was built, want it refused")
	}
}
