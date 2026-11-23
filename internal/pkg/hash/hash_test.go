package hash

import "testing"

func TestPasswordHashAndCompare(t *testing.T) {
	h, err := Password("mypassword")
	if err != nil {
		t.Fatal(err)
	}
	if !ComparePassword(h, "mypassword") {
		t.Error("should match")
	}
	if ComparePassword(h, "wrong") {
		t.Error("should not match")
	}
}