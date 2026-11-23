package validator

import (
	"errors"
	"net/mail"
	"strings"
)

var (
	ErrEmailRequired    = errors.New("email is required")
	ErrEmailInvalid     = errors.New("email is invalid")
	ErrPasswordRequired = errors.New("password is required")
	ErrPasswordTooShort = errors.New("password must be at least 6 characters")
	ErrTitleRequired    = errors.New("title is required")
	ErrTitleTooLong     = errors.New("title must be at most 255 characters")
	ErrPriceNegative    = errors.New("price must be non-negative")
)

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return ErrEmailRequired
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return ErrEmailInvalid
	}
	return nil
}

func ValidatePassword(pw string) error {
	if pw == "" {
		return ErrPasswordRequired
	}
	if len(pw) < 6 {
		return ErrPasswordTooShort
	}
	return nil
}

func ValidateProduct(title string, price float64) error {
	title = strings.TrimSpace(title)
	if title == "" {
		return ErrTitleRequired
	}
	if len(title) > 255 {
		return ErrTitleTooLong
	}
	if price < 0 {
		return ErrPriceNegative
	}
	return nil
}