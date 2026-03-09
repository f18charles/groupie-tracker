package models

import (
	"testing"
)

func TestArtist_GetName(t *testing.T) {
	artist := Artist{
		Name: "The Hoopies",
	}
	expected := "The Hoopies"
	got := artist.GetName()

	if got != expected {
		t.Errorf("GetName() = %s, want %s", got, expected)
	}
}
