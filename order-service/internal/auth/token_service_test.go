package auth

import (
	"testing"

	"github.com/google/uuid"
	"github.com/golang-jwt/jwt"
	"time"
)

func createTestToken(t *testing.T,secret string,  claims jwt.MapClaims, method jwt.SigningMethod ) string {
	t.Helper()
	token := jwt.NewWithClaims(method, claims)
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("Failed to sign token: %v", err)
	}
	return tokenString
}

func TestTokenServiceValidateToken(t *testing.T) {
	secret := "TestSecretKey"
	tokenService := NewTokenService(secret)
	userID := uuid.New()

	tests:= []struct {
		name string
		claims jwt.MapClaims
		method jwt.SigningMethod
		secret string
		wantID uuid.UUID
		wantErr bool
	}{
		{
			name: "Valid token",
			claims: jwt.MapClaims{"user_id": userID.String()},
			method: jwt.SigningMethodHS256,
			secret: secret,
			wantID: userID,
			wantErr: false,
		},
		{
			name: "Invalid signing method",
			claims: jwt.MapClaims{"user_id": userID.String()},
			method: jwt.SigningMethodHS384,
			secret: secret,
			wantID: uuid.Nil,
			wantErr: true,
		},
		{
			name: "Invalid user ID format",
			claims: jwt.MapClaims{"user_id": "invalid-uuid"},
			method: jwt.SigningMethodHS256,
			secret: secret,
			wantID: uuid.Nil,
			wantErr: true,
		},
		{
			name: "Nil user ID",
			claims: jwt.MapClaims{"user_id": uuid.Nil.String()},
			method: jwt.SigningMethodHS256,
			secret: secret,
			wantID: uuid.Nil,
			wantErr: true,
		},
		{
			name: "Missing user ID",
			claims: jwt.MapClaims{},
			method: jwt.SigningMethodHS256,
			secret: secret,
			wantID: uuid.Nil,
			wantErr: true,
		},
		{
    		name:    "Invalid user ID type",
    		claims:  jwt.MapClaims{"user_id": 123},
    		method:  jwt.SigningMethodHS256,
			secret: secret,
    		wantID:  uuid.Nil,
    		wantErr: true,
		},
		{
			name: "Expired token",
			claims: jwt.MapClaims{"user_id": userID.String(),
			 						"exp": time.Now().Add(-1 * time.Hour).Unix()},
			method: jwt.SigningMethodHS256,
			secret: secret,
			wantID: uuid.Nil,
			wantErr: true,	
		},
		{
			name: "Invalid signature",
			claims: jwt.MapClaims{"user_id": userID.String()},
			method: jwt.SigningMethodHS256,
			secret: "WrongSecretKey",
			wantID: uuid.Nil,
			wantErr: true,
		},
	}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tokenString := createTestToken(t, tt.secret, tt.claims, tt.method)
				gotID, err := tokenService.ValidateToken(tokenString)
				if (err != nil) != tt.wantErr {
					t.Errorf("ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
					return
				}
				if gotID != tt.wantID {
					t.Errorf("ValidateToken() gotID = %v, want %v", gotID, tt.wantID)
				}
			})
		}
}

func TestTokenServiceValidateMalformedToken(t *testing.T) {
    tokenService := NewTokenService("TestSecretKey")

    userID, err := tokenService.ValidateToken("invalid-token")

    if err == nil {
        t.Fatal("expected error for malformed token")
    }

    if userID != uuid.Nil {
        t.Errorf("expected nil UUID, got %v", userID)
    }
}