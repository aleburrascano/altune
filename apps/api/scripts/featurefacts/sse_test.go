package main

import (
	"slices"
	"testing"
)

func TestStreams_PairsEachPayloadWithItsTypeAndPublishers(t *testing.T) {
	sources := writeTree(t, map[string]string{
		"shared/events/event_type.go": `package events

type EventType string

const (
	TypeTrackDeleted EventType = "track_deleted"
	typeNeverSent    EventType = "never_sent"
)
`,
		"shared/events/payloads.go": `package events

type TrackDeleted struct{}

func (TrackDeleted) EventType() EventType { return TypeTrackDeleted }

type NeverSent struct{}

func (NeverSent) EventType() EventType { return typeNeverSent }
`,
		"library/service/delete.go": `package service

func f() { s.events.Publish(ctx, user, events.TrackDeleted{TrackID: "x"}) }
`,
		"search/service/delete.go": `package service

func f() { bus.Publish(ctx, user, events.TrackDeleted{}) }
func g() { forward.Publish(ctx, user, payload) }
`,
	})

	got := streams(sources)

	if len(got) != 2 {
		t.Fatalf("streams = %v, want two", got)
	}
	if got[0].Type != "never_sent" || len(got[0].Publishers) != 0 {
		t.Errorf("first = %+v, want never_sent with no publisher", got[0])
	}
	if got[1].Type != "track_deleted" || got[1].Payload != "TrackDeleted" || !slices.Equal(got[1].Publishers, []string{"library/service", "search/service"}) {
		t.Errorf("second = %+v, want track_deleted published by library/service and search/service", got[1])
	}
}
