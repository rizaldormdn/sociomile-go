package services

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"sociomile/modules/auth/dto"
	"sociomile/modules/auth/interfaces"
	"sociomile/modules/auth/models"
	"sociomile/pkg/events"
	"sociomile/pkg/validator"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type CustomClaims struct {
	TenantID uint   `json:"tenant_id"`
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	authRepositoryInterface interfaces.AuthRepositoryInterface
	jwtSecret               []byte
	tokenTTL                time.Duration
	RefreshTokenTTL         time.Duration
	publisher               events.PublisherInterface
}

func NewAuthService(
	authRepositoryInterface interfaces.AuthRepositoryInterface,
	jwtSecret string,
	publisher events.PublisherInterface,
) *AuthService {
	return &AuthService{
		authRepositoryInterface: authRepositoryInterface,
		jwtSecret:               []byte(jwtSecret),
		tokenTTL:                15 * time.Minute,
		RefreshTokenTTL:         7 * 24 * time.Hour,
		publisher:               publisher,
	}
}

func (s *AuthService) validateInput(username, email, password, role string) error {
	if len(username) < 3 {
		return validator.NewValidationError("Username must be at least 3 characters")
	}
	if len(username) > 50 {
		return validator.NewValidationError("Username must not exceed 50 characters")
	}

	if email == "" {
		return validator.NewValidationError("Email is required")
	}
	if _, err := mail.ParseAddress(email); err != nil {
		return validator.NewValidationError("Invalid email format")
	}

	if len(password) < 8 {
		return validator.NewValidationError("Password must be at least 8 characters")
	}
	if len(password) > 100 {
		return validator.NewValidationError("Password must not exceed 100 characters")
	}

	allowedRoles := map[string]bool{
		"admin": true,
		"agent": true,
	}

	if !allowedRoles[role] {
		return validator.NewValidationError("Role must be admin or agent")
	}

	return nil
}

func (s *AuthService) ValidateToken(tokenStr string) (*CustomClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := token.Claims.(*CustomClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}

func (s *AuthService) generateJWT(user *models.User) (string, error) {
	now := time.Now()
	claims := &CustomClaims{
		TenantID: user.TenantID,
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(s.tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "sociomile-auth",
			Subject:   fmt.Sprintf("user:%d", user.ID),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(s.jwtSecret)
}

func (s *AuthService) generateRefreshToken() string {
	b := make([]byte, 32)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *AuthService) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func (s *AuthService) Register(
	ctx context.Context,
	tenantID uint,
	username, email, password, role string,
) (uint, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if err := s.validateInput(username, email, password, role); err != nil {
		return 0, err
	}

	existingUser, err := s.authRepositoryInterface.FindByEmail(ctx, email)
	if err != nil {
		return 0, err
	}
	if existingUser != nil {
		return 0, validator.NewConflictError("Email already exist")
	}

	hashedPassword, err := s.hashPassword(password)
	if err != nil {
		return 0, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{
		TenantID: tenantID,
		Username: username,
		Email:    email,
		Password: hashedPassword,
		Role:     role,
	}

	if err := s.authRepositoryInterface.Create(ctx, user); err != nil {
		return 0, err
	}

	s.publisher.Publish(ctx, events.Event{
		TenantID:     tenantID,
		EventType:    events.UserRegistered,
		ActorID:      &user.ID,
		ActorRole:    role,
		ResourceType: "user",
		ResourceID:   user.ID,
		Payload: map[string]interface{}{
			"username": username,
			"email":    email,
			"role":     role,
		},
	})

	return user.ID, nil
}

func (s *AuthService) Login(
	ctx context.Context,
	email, password string,
) (*dto.LoginResponseData, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.authRepositoryInterface.FindByEmail(ctx, email)
	if err != nil || user == nil {
		return nil, validator.NewValidationError("Invalid Email or Password")
	}

	if user.Status == "inactive" {
		return nil, validator.NewValidationError("Account is inactive")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, validator.NewValidationError("Invalid Password")
	}
	accessToken, err := s.generateJWT(user)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken := s.generateRefreshToken()
	refreshTokenModel := &models.RefreshToken{
		UserID:    user.ID,
		TenantID:  user.TenantID,
		Token:     refreshToken,
		ExpiresAt: time.Now().Add(s.RefreshTokenTTL),
	}

	if err := s.authRepositoryInterface.CreateRefreshToken(ctx, refreshTokenModel); err != nil {
		return nil, fmt.Errorf("failed to create refresh token: %w", err)
	}

	s.publisher.Publish(ctx, events.Event{
		TenantID:     user.TenantID,
		EventType:    events.UserLoggedIn,
		ActorID:      &user.ID,
		ActorRole:    user.Role,
		ResourceType: "user",
		ResourceID:   user.ID,
		Payload: map[string]interface{}{
			"username": user.Username,
			"email":    user.Email,
		},
	})

	return &dto.LoginResponseData{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *AuthService) FindAgent(ctx context.Context, tenantID uint) ([]dto.UserAgentData, error) {
	agents, err := s.authRepositoryInterface.FindAgent(ctx, tenantID)
	log.Printf("AuthService FindAgent: tenantID=%d, agents found=%d", tenantID, len(agents))
	if err != nil {
		return nil, err
	}
	return agents, nil
}
