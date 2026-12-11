package exceptions

import (
	"encoding/json"
	"sync"
	"testing"
)

func TestResetErrorsEmptiesTheList(t *testing.T) {
	t.Cleanup(ResetErrors)
	ResetErrors()
	AddError("first", GENERIC_ERROR, "first", GENERIC_ERROR)
	if got := GetErrors(); len(got) != 1 {
		t.Fatalf("got %d errors, want 1", len(got))
	}

	ResetErrors()
	if got := GetErrors(); len(got) != 0 {
		t.Errorf("got %v after a reset, want none", got)
	}

	AddError("second", GENERIC_ERROR, "second", GENERIC_ERROR)
	if got := GetErrors(); len(got) != 1 || got[0].Public.Description != "second" {
		t.Errorf("got %v, want only the second error", got)
	}
}

func TestGetErrorsReturnsACopy(t *testing.T) {
	t.Cleanup(ResetErrors)
	ResetErrors()
	AddError("first", GENERIC_ERROR, "first", GENERIC_ERROR)

	got := GetErrors()
	ResetErrors()
	AddError("second", GENERIC_ERROR, "second", GENERIC_ERROR)
	if got[0].Public.Description != "first" {
		t.Errorf("a later error changed the returned list to %v", got)
	}

	latest := GetErrors()
	latest[0].Public.Description = "edited"
	if now := GetErrors(); now[0].Public.Description != "second" {
		t.Errorf("editing the returned list changed the stored errors to %v", now)
	}
}

func TestEmptyErrorsMarshalAsNull(t *testing.T) {
	t.Cleanup(ResetErrors)
	AddError("first", GENERIC_ERROR, "first", GENERIC_ERROR)
	ResetErrors()
	raw, err := json.Marshal(GetErrors())
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != "null" {
		t.Errorf("got %s, want null", raw)
	}
}

func TestErrorsCanBeUsedConcurrently(t *testing.T) {
	t.Cleanup(ResetErrors)
	ResetErrors()
	var wg sync.WaitGroup
	for range 50 {
		wg.Go(func() {
			AddError("e", GENERIC_ERROR, "e", GENERIC_ERROR)
			_ = GetErrors()
		})
	}
	wg.Wait()
	if got := len(GetErrors()); got != 50 {
		t.Errorf("got %d errors, want 50", got)
	}
}
