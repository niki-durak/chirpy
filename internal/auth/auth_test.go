package auth

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestMakeAndValidateJWT(t *testing.T){
	userID := uuid.New()
	token, err := MakeJWT(userID, "secret", time.Hour)
	if err != nil{
		t.Fatalf("%v", err)
	}
	got, err := ValidateJWT(token, "secret")
	if err != nil{
		t.Fatalf("%v", err)
	}
	if userID != got{
		t.Errorf("got %v, want %v", got, userID)
	}
}


func TestExpiredJWT(t *testing.T){
	userID := uuid.New()
	token, err := MakeJWT(userID, "secret", -time.Hour)
	if err != nil{
		t.Fatalf("%v", err)
	}
	_, err = ValidateJWT(token, "secret")
	if err == nil{
		t.Fatalf("expected error for expired token")
	}
}

func TestWrongSecret(t *testing.T){
	userID := uuid.New()
	token, err := MakeJWT(userID, "secret", time.Hour)
	if err != nil{
		t.Fatalf("%v", err)
	}
	_, err = ValidateJWT(token, "not secret")
	if err == nil{
		t.Fatalf("expected error for wrong secret")
	}
}