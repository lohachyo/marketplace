package validator

import "testing"

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		email string
		valid bool
	}{
		{"user@example.com", true},
		{"", false},
		{"invalid", false},
		{"a@b.c", true},
	}
	for _, tt := range tests {
		err := ValidateEmail(tt.email)
		if (err == nil) != tt.valid {
			t.Errorf("ValidateEmail(%q) = %v, want valid=%v", tt.email, err, tt.valid)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword(""); err == nil {
		t.Error("empty password should fail")
	}
	if err := ValidatePassword("12345"); err == nil {
		t.Error("short password should fail")
	}
	if err := ValidatePassword("123456"); err != nil {
		t.Errorf("valid password failed: %v", err)
	}
}

func TestValidateProduct(t *testing.T) {
	if err := ValidateProduct("", 10); err == nil {
		t.Error("empty title should fail")
	}
	if err := ValidateProduct("OK", -1); err == nil {
		t.Error("negative price should fail")
	}
	if err := ValidateProduct("OK", 10); err != nil {
		t.Errorf("valid product failed: %v", err)
	}
}