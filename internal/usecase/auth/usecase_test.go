package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/auth"
	"FlowerApplication/internal/usecase/auth/mocks"
	"FlowerApplication/internal/usecase/errs"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestUseCase_Register(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 19, 0, 0, 0, 123000000, time.UTC)

	tests := []struct {
		name      string
		in        auth.RegisterInput
		stub      func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, clock *mocks.MockClock)
		wantErr   error
		wantID    string
		wantRole  string
	}{
		{
			name:    "validation",
			in:      auth.RegisterInput{Name: "", Email: "a@b.com", Password: "x"},
			stub:    func(_ *mocks.MockUserRepository, _ *mocks.MockPasswordHasher, _ *mocks.MockClock) {},
			wantErr: errs.ErrValidation,
		},
		{
			name: "already_exists",
			in:   auth.RegisterInput{Name: "n", Email: "a@b.com", Password: "x"},
			stub: func(users *mocks.MockUserRepository, _ *mocks.MockPasswordHasher, _ *mocks.MockClock) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{ID: "u1"}, nil)
			},
			wantErr: errs.ErrAlreadyExists,
		},
		{
			name: "repo_error",
			in:   auth.RegisterInput{Name: "n", Email: "a@b.com", Password: "x"},
			stub: func(users *mocks.MockUserRepository, _ *mocks.MockPasswordHasher, _ *mocks.MockClock) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{}, errors.New("db down"))
			},
			wantErr: errors.New("db down"),
		},
		{
			name: "hash_failed",
			in:   auth.RegisterInput{Name: "n", Email: "a@b.com", Password: "x"},
			stub: func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, _ *mocks.MockClock) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{}, errs.ErrNotFound)
				hasher.EXPECT().Hash(mock.Anything, "x").Return("", errs.ErrHashFailed)
			},
			wantErr: errs.ErrHashFailed,
		},
		{
			name: "success_default_role",
			in:   auth.RegisterInput{Name: "  n  ", Email: "  a@b.com  ", Password: "x"},
			stub: func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, clock *mocks.MockClock) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{}, errs.ErrNotFound)
				hasher.EXPECT().Hash(mock.Anything, "x").Return("hash", nil)
				clock.EXPECT().Now().Return(now)
				users.EXPECT().Create(mock.Anything, mock.MatchedBy(func(u domain.User) bool {
					return u.Email == "a@b.com" && u.PasswordHash == "hash"
				})).Return("id123", nil)
			},
			wantID:   "id123",
			wantRole: "user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			users := mocks.NewMockUserRepository(t)
			hasher := mocks.NewMockPasswordHasher(t)
			tokens := mocks.NewMockTokenIssuer(t)
			clock := mocks.NewMockClock(t)

			tt.stub(users, hasher, clock)
			uc := auth.New(users, hasher, tokens, clock, auth.Config{TokenTTL: 7 * 24 * time.Hour})

			out, err := uc.Register(context.Background(), tt.in)
			if tt.wantErr != nil {
				require.Error(t, err)
				if errors.Is(tt.wantErr, err) {
					require.ErrorIs(t, err, tt.wantErr)
				} else {
					require.Equal(t, tt.wantErr.Error(), err.Error())
				}
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.wantID, out.ID)
			require.Equal(t, tt.wantRole, out.Role)
		})
	}
}

func TestUseCase_Login(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		in      auth.LoginInput
		stub    func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, tokens *mocks.MockTokenIssuer)
		wantErr error
	}{
		{
			name:    "validation",
			in:      auth.LoginInput{Email: "", Password: "x"},
			stub:    func(_ *mocks.MockUserRepository, _ *mocks.MockPasswordHasher, _ *mocks.MockTokenIssuer) {},
			wantErr: errs.ErrValidation,
		},
		{
			name: "not_found",
			in:   auth.LoginInput{Email: "a@b.com", Password: "x"},
			stub: func(users *mocks.MockUserRepository, _ *mocks.MockPasswordHasher, _ *mocks.MockTokenIssuer) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{}, errs.ErrNotFound)
			},
			wantErr: errs.ErrNotFound,
		},
		{
			name: "wrong_password",
			in:   auth.LoginInput{Email: "a@b.com", Password: "x"},
			stub: func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, _ *mocks.MockTokenIssuer) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{ID: "u1", PasswordHash: "h"}, nil)
				hasher.EXPECT().Compare(mock.Anything, "h", "x").Return(errors.New("mismatch"))
			},
			wantErr: errs.ErrUnauthorized,
		},
		{
			name: "token_fail",
			in:   auth.LoginInput{Email: "a@b.com", Password: "x"},
			stub: func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, tokens *mocks.MockTokenIssuer) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{ID: "u1", Role: domain.UserRoleUser, PasswordHash: "h"}, nil)
				hasher.EXPECT().Compare(mock.Anything, "h", "x").Return(nil)
				tokens.EXPECT().Issue(mock.Anything, "u1", "user", mock.Anything).Return("", errs.ErrTokenIssueFailed)
			},
			wantErr: errs.ErrTokenIssueFailed,
		},
		{
			name: "success",
			in:   auth.LoginInput{Email: "a@b.com", Password: "x"},
			stub: func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, tokens *mocks.MockTokenIssuer) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{ID: "u1", Role: domain.UserRoleUser, PasswordHash: "h", Name: "n", Email: "a@b.com", City: "c"}, nil)
				hasher.EXPECT().Compare(mock.Anything, "h", "x").Return(nil)
				tokens.EXPECT().Issue(mock.Anything, "u1", "user", mock.Anything).Return("tok", nil)
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			users := mocks.NewMockUserRepository(t)
			hasher := mocks.NewMockPasswordHasher(t)
			tokens := mocks.NewMockTokenIssuer(t)
			clock := mocks.NewMockClock(t)
			tt.stub(users, hasher, tokens)
			uc := auth.New(users, hasher, tokens, clock, auth.Config{TokenTTL: 7 * 24 * time.Hour})
			_, err := uc.Login(context.Background(), tt.in)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}

func TestUseCase_ResetPassword(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 5, 19, 1, 2, 3, 0, time.UTC)

	tests := []struct {
		name    string
		in      auth.ResetPasswordInput
		stub    func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, clock *mocks.MockClock)
		wantErr error
	}{
		{
			name:    "validation",
			in:      auth.ResetPasswordInput{Email: "", NewPassword: "x"},
			stub:    func(_ *mocks.MockUserRepository, _ *mocks.MockPasswordHasher, _ *mocks.MockClock) {},
			wantErr: errs.ErrValidation,
		},
		{
			name: "not_found",
			in:   auth.ResetPasswordInput{Email: "a@b.com", NewPassword: "x"},
			stub: func(users *mocks.MockUserRepository, _ *mocks.MockPasswordHasher, _ *mocks.MockClock) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{}, errs.ErrNotFound)
			},
			wantErr: errs.ErrNotFound,
		},
		{
			name: "hash_fail",
			in:   auth.ResetPasswordInput{Email: "a@b.com", NewPassword: "x"},
			stub: func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, _ *mocks.MockClock) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{ID: "u1"}, nil)
				hasher.EXPECT().Hash(mock.Anything, "x").Return("", errs.ErrHashFailed)
			},
			wantErr: errs.ErrHashFailed,
		},
		{
			name: "success",
			in:   auth.ResetPasswordInput{Email: "a@b.com", NewPassword: "x"},
			stub: func(users *mocks.MockUserRepository, hasher *mocks.MockPasswordHasher, clock *mocks.MockClock) {
				users.EXPECT().FindByEmail(mock.Anything, "a@b.com").Return(domain.User{ID: "u1"}, nil)
				hasher.EXPECT().Hash(mock.Anything, "x").Return("h2", nil)
				clock.EXPECT().Now().Return(now)
				users.EXPECT().UpdatePasswordByEmail(mock.Anything, "a@b.com", "h2", now).Return(nil)
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			users := mocks.NewMockUserRepository(t)
			hasher := mocks.NewMockPasswordHasher(t)
			tokens := mocks.NewMockTokenIssuer(t)
			clock := mocks.NewMockClock(t)
			tt.stub(users, hasher, clock)
			uc := auth.New(users, hasher, tokens, clock, auth.Config{})
			err := uc.ResetPassword(context.Background(), tt.in)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
		})
	}
}
