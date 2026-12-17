package users

import "testing"

func TestValidHandle(t *testing.T) {
	if !validHandle.MatchString("alice") {
		t.Fatal("alice should be a valid handle")
	}
}
