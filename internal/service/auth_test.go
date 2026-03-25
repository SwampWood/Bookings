package service

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthService_GenerateToken(t *testing.T) {
	service := NewAuthService("test-secret")

	tests := []struct {
		name    string
		role    string
		wantErr bool
	}{
		{"admin role", "admin", false},
		{"user role", "user", false},
		{"invalid role", "invalid", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := service.GenerateToken(tt.role)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)
			}
		})
	}
}

func TestAuthService_ParseToken(t *testing.T) {
	service := NewAuthService("test-secret")

	adminToken, err := service.GenerateToken("admin")
	require.NoError(t, err)

	userToken, err := service.GenerateToken("user")
	require.NoError(t, err)

	tests := []struct {
		name       string
		token      string
		wantUserID string
		wantRole   string
		wantErr    bool
	}{
		{
			name:       "valid admin token",
			token:      adminToken,
			wantUserID: "00000000-0000-0000-0000-000000000001",
			wantRole:   "admin",
			wantErr:    false,
		},
		{
			name:       "valid user token",
			token:      userToken,
			wantUserID: "00000000-0000-0000-0000-000000000002",
			wantRole:   "user",
			wantErr:    false,
		},
		{
			name:    "invalid token",
			token:   "invalid-token",
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userID, role, err := service.ParseToken(tt.token)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantUserID, userID)
				assert.Equal(t, tt.wantRole, role)
			}
		})
	}
}

func Test_dummyId(t *testing.T) {
	tests := []struct {
		name     string
		role     string
		expected string
	}{
		{"admin", "admin", "00000000-0000-0000-0000-000000000001"},
		{"user", "user", "00000000-0000-0000-0000-000000000002"},
		{"unknown", "unknown", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := dummyId(tt.role)
			assert.Equal(t, tt.expected, result)
		})
	}
}
