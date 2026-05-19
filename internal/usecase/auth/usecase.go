package auth

import (
	"context"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (domain.User, error)
	Create(ctx context.Context, user domain.User) (id string, err error)
	UpdatePasswordByEmail(ctx context.Context, email string, passwordHash string, updatedAt time.Time) error
}

type PasswordHasher interface {
	Hash(ctx context.Context, password string) (string, error)
	Compare(ctx context.Context, passwordHash string, password string) error
}

type TokenIssuer interface {
	Issue(ctx context.Context, userID string, role string, ttl time.Duration) (string, error)
}

type Clock interface {
	Now() time.Time
}

type UseCase struct {
	users   UserRepository
	hasher  PasswordHasher
	tokens  TokenIssuer
	clock   Clock
	tokenTTL time.Duration
}

type Config struct {
	TokenTTL time.Duration
}

func New(users UserRepository, hasher PasswordHasher, tokens TokenIssuer, clock Clock, cfg Config) *UseCase {
	ttl := cfg.TokenTTL
	if ttl == 0 {
		ttl = 7 * 24 * time.Hour
	}
	return &UseCase{
		users:    users,
		hasher:   hasher,
		tokens:   tokens,
		clock:    clock,
		tokenTTL: ttl,
	}
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
	City     string
	Role     string
	Phone    string
	ShopName string
}

type RegisterOutput struct {
	ID       string
	Name     string
	Email    string
	Role     string
	City     string
	Phone    string
	ShopName string
}

func (uc *UseCase) Register(ctx context.Context, in RegisterInput) (RegisterOutput, error) {
	in.Email = strings.TrimSpace(in.Email)
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || in.Email == "" || in.Password == "" {
		return RegisterOutput{}, errs.ErrValidation
	}

	_, err := uc.users.FindByEmail(ctx, in.Email)
	if err == nil {
		return RegisterOutput{}, errs.ErrAlreadyExists
	}
	// Не различаем "not found" и другие ошибки здесь, чтобы поведение было эквивалентно старому коду:
	// если репозиторий вернул ошибку "not found" — продолжаем, иначе пробрасываем.
	if err != nil && err != errs.ErrNotFound {
		return RegisterOutput{}, err
	}

	hashed, err := uc.hasher.Hash(ctx, in.Password)
	if err != nil {
		return RegisterOutput{}, err
	}

	role := strings.TrimSpace(in.Role)
	if role == "" {
		role = string(domain.UserRoleUser)
	}

	now := uc.clock.Now()
	user := domain.User{
		Name:         in.Name,
		Email:        in.Email,
		PasswordHash: hashed,
		Role:         domain.UserRole(role),
		City:         strings.TrimSpace(in.City),
		Phone:        strings.TrimSpace(in.Phone),
		ShopName:     strings.TrimSpace(in.ShopName),
		Status:       "active",
		CreatedAt:    now,
		UpdatedAt:    now,
		Rating:       0,
		TotalReviews: 0,
	}
	if err := user.ValidateForRegister(); err != nil {
		return RegisterOutput{}, errs.ErrValidation
	}

	id, err := uc.users.Create(ctx, user)
	if err != nil {
		return RegisterOutput{}, err
	}

	return RegisterOutput{
		ID:       id,
		Name:     user.Name,
		Email:    user.Email,
		Role:     string(user.Role),
		City:     user.City,
		Phone:    user.Phone,
		ShopName: user.ShopName,
	}, nil
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	Token string
	User  RegisterOutput
}

func (uc *UseCase) Login(ctx context.Context, in LoginInput) (LoginOutput, error) {
	in.Email = strings.TrimSpace(in.Email)
	in.Password = strings.TrimSpace(in.Password)
	if in.Email == "" || in.Password == "" {
		return LoginOutput{}, errs.ErrValidation
	}

	user, err := uc.users.FindByEmail(ctx, in.Email)
	if err != nil {
		if err == errs.ErrNotFound {
			return LoginOutput{}, errs.ErrNotFound
		}
		return LoginOutput{}, err
	}

	if err := uc.hasher.Compare(ctx, user.PasswordHash, in.Password); err != nil {
		return LoginOutput{}, errs.ErrUnauthorized
	}

	token, err := uc.tokens.Issue(ctx, user.ID, string(user.Role), uc.tokenTTL)
	if err != nil {
		return LoginOutput{}, err
	}

	return LoginOutput{
		Token: token,
		User: RegisterOutput{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  string(user.Role),
			City:  user.City,
		},
	}, nil
}

type ResetPasswordInput struct {
	Email       string
	NewPassword string
}

func (uc *UseCase) ResetPassword(ctx context.Context, in ResetPasswordInput) error {
	in.Email = strings.TrimSpace(in.Email)
	if in.Email == "" || in.NewPassword == "" {
		return errs.ErrValidation
	}

	_, err := uc.users.FindByEmail(ctx, in.Email)
	if err != nil {
		if err == errs.ErrNotFound {
			return errs.ErrNotFound
		}
		return err
	}

	hashed, err := uc.hasher.Hash(ctx, in.NewPassword)
	if err != nil {
		return err
	}

	return uc.users.UpdatePasswordByEmail(ctx, in.Email, hashed, uc.clock.Now())
}

