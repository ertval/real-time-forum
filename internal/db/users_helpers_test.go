package db

import "testing"

func TestValidateCreateUser_RejectsExcessiveAge(t *testing.T) {
	req := CreateUserRequest{
		Username:  "alice",
		Email:     "alice@example.com",
		Password:  "password123",
		FirstName: "A",
		LastName:  "B",
		Age:       200,
		Gender:    "f",
	}
	if err := validateCreateUser(req); err == nil {
		t.Fatal("expected error rejecting age 200 (above upper bound)")
	}
}

func TestValidateCreateUser_AcceptsReasonableAge(t *testing.T) {
	req := CreateUserRequest{
		Username:  "alice",
		Email:     "alice@example.com",
		Password:  "password123",
		FirstName: "A",
		LastName:  "B",
		Age:       30,
		Gender:    "f",
	}
	if err := validateCreateUser(req); err != nil {
		t.Fatalf("unexpected error for reasonable age: %v", err)
	}
}
