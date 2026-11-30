package greeter

import (
	"errors"
	"testing"
)

func TestGreet_Success(t *testing.T) {
	got, err := Greet("  Alex  ")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	want := "Hello, Alex! Welcome to Go."
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGreet_EmptyName(t *testing.T) {
	_, err := Greet("   ")
	if !errors.Is(err, ErrEmptyName) {
		t.Errorf("expected ErrEmptyName, got %v", err)
	}
}
