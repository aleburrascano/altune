package contracttest

import (
	"altune/api/playback/internal/ports"
	"altune/api/shared/ids"
	"slices"
	"testing"

	"github.com/google/uuid"
)

type DeletedUserDataSubject struct {
	Lister     ports.DeletedUserDataLister
	StoreQueue func(t *testing.T, owner ids.UserId)
	Register   func(t *testing.T, owner ids.UserId)
}

const wholeTableWindow = 1000

func DeletedUserDataListerContract(t *testing.T, newSubject func(t *testing.T) DeletedUserDataSubject) {
	t.Helper()
	contract := map[string]func(t *testing.T, s DeletedUserDataSubject){
		"an owner whose identity is gone is offered and a registered one is not": contractOnlyOwnersWithoutIdentityAreOffered,
		"an empty identity store offers no one":                                  contractEmptyIdentityStoreOffersNoOne,
		"pages walk the owners in key order":                                     contractPagesWalkOwnersInKeyOrder,
	}
	for name, check := range contract {
		t.Run(name, func(t *testing.T) { check(t, newSubject(t)) })
	}
}

func orphanedOwners(t *testing.T, s DeletedUserDataSubject) []ids.UserId {
	t.Helper()
	var owners []ids.UserId
	var after ids.UserId
	for {
		page, err := s.Lister.ListOwnersWithoutIdentity(t.Context(), after, wholeTableWindow)
		if err != nil {
			t.Fatalf("ListOwnersWithoutIdentity: %v", err)
		}
		owners = append(owners, page.Orphaned...)
		if page.Done {
			return owners
		}
		after = page.Next
	}
}

func contractOnlyOwnersWithoutIdentityAreOffered(t *testing.T, s DeletedUserDataSubject) {
	deleted, stillRegistered := ids.NewUserId(ids.Real()), ids.NewUserId(ids.Real())
	s.StoreQueue(t, deleted)
	s.StoreQueue(t, stillRegistered)
	s.Register(t, stillRegistered)

	owners := orphanedOwners(t, s)

	if !slices.Contains(owners, deleted) {
		t.Errorf("the owner whose account was deleted is not up for erasure; got %v", owners)
	}
	if slices.Contains(owners, stillRegistered) {
		t.Error("an owner whose account still exists was offered up for erasure")
	}
}

func contractEmptyIdentityStoreOffersNoOne(t *testing.T, s DeletedUserDataSubject) {
	s.StoreQueue(t, ids.NewUserId(ids.Real()))

	owners := orphanedOwners(t, s)

	if len(owners) != 0 {
		t.Errorf("an identity store showing no identities offered %d accounts for erasure, want 0", len(owners))
	}
}

func contractPagesWalkOwnersInKeyOrder(t *testing.T, s DeletedUserDataSubject) {
	owners := []ids.UserId{
		ids.NewUserId(uuid.MustParse("10000000-0000-4000-8000-000000000000")),
		ids.NewUserId(uuid.MustParse("20000000-0000-4000-8000-000000000000")),
		ids.NewUserId(uuid.MustParse("30000000-0000-4000-8000-000000000000")),
	}
	for _, owner := range owners {
		s.StoreQueue(t, owner)
	}
	s.Register(t, owners[0])

	first, err := s.Lister.ListOwnersWithoutIdentity(t.Context(), ids.UserId{}, 2)
	if err != nil {
		t.Fatalf("ListOwnersWithoutIdentity(first page): %v", err)
	}
	if first.Done || first.Next != owners[1] || !slices.Equal(first.Orphaned, owners[1:2]) {
		t.Fatalf("first page = %+v, want owner 2 orphaned, the cursor on owner 2 and more to scan", first)
	}

	second, err := s.Lister.ListOwnersWithoutIdentity(t.Context(), first.Next, 2)
	if err != nil {
		t.Fatalf("ListOwnersWithoutIdentity(second page): %v", err)
	}
	if !second.Done || second.Next != owners[2] || !slices.Equal(second.Orphaned, owners[2:]) {
		t.Fatalf("second page = %+v, want owner 3 orphaned and the pass done", second)
	}
}
