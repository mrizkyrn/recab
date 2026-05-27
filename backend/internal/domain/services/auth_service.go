package services

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/mrizkyrn/recab/backend/internal/config"
	"github.com/mrizkyrn/recab/backend/internal/domain/errors"
	"github.com/mrizkyrn/recab/backend/internal/domain/models"
	"github.com/mrizkyrn/recab/backend/internal/repository"
)

type AuthService interface {
	Register(req *models.RegisterRequest) (*models.AuthResponse, string, error)
	Login(req *models.LoginRequest) (*models.AuthResponse, string, error)
	ValidateToken(tokenString string) (*models.User, error)
}

type authService struct {
	userRepo repository.UserRepository
	jwtCfg   config.JWTConfig
}

func NewAuthService(userRepo repository.UserRepository, jwtCfg config.JWTConfig) AuthService {
	return &authService{
		userRepo: userRepo,
		jwtCfg:   jwtCfg,
	}
}

func (s *authService) Register(req *models.RegisterRequest) (*models.AuthResponse, string, error) {
	// Sanitize input
	req.Username = strings.TrimSpace(strings.ToLower(req.Username))
	req.FullName = strings.TrimSpace(req.FullName)

	// Check if user already exists
	existingUser, err := s.userRepo.GetByUsername(req.Username)
	if err == nil && existingUser != nil {
		return nil, "", errors.ErrUserAlreadyExists
	}

	// Create new user
	user := &models.User{
		Username: req.Username,
		FullName: req.FullName,
	}

	if err := user.HashPassword(req.Password); err != nil {
		return nil, "", fmt.Errorf("failed to hash password: %w", err)
	}

	if err := s.userRepo.Create(user); err != nil {
		// Check if it's a duplicate key error from database
		if isDuplicateKeyError(err) {
			return nil, "", errors.ErrUserAlreadyExists
		}
		return nil, "", fmt.Errorf("failed to create user: %w", err)
	}

	// Generate JWT token
	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return &models.AuthResponse{
		User: *user,
	}, token, nil
}

func (s *authService) Login(req *models.LoginRequest) (*models.AuthResponse, string, error) {
	// Sanitize input
	req.Username = strings.TrimSpace(strings.ToLower(req.Username))

	// Get user by username
	user, err := s.userRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, "", errors.ErrInvalidCredentials
	}

	// Check password
	if !user.CheckPassword(req.Password) {
		return nil, "", errors.ErrInvalidCredentials
	}

	// Generate JWT token
	token, err := s.generateToken(user)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate token: %w", err)
	}

	return &models.AuthResponse{
		User: *user,
	}, token, nil
}

func (s *authService) ValidateToken(tokenString string) (*models.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtCfg.Secret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userIDStr, ok := claims["sub"].(string)
		if !ok {
			return nil, errors.ErrInvalidToken
		}

		userID, err := strconv.Atoi(userIDStr)
		if err != nil {
			return nil, errors.ErrInvalidToken
		}

		user, err := s.userRepo.GetByID(userID)
		if err != nil {
			return nil, errors.ErrUserNotFound
		}

		return user, nil
	}

	return nil, errors.ErrInvalidToken
}

func (s *authService) generateToken(user *models.User) (string, error) {
	claims := jwt.MapClaims{
		"sub": strconv.Itoa(user.ID),
		"iat": time.Now().Unix(),
		"exp": time.Now().Add(s.jwtCfg.ExpiresIn).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtCfg.Secret))
}

// Helper function to check if error is a duplicate key constraint violation
func isDuplicateKeyError(err error) bool {
	return err != nil && (fmt.Sprintf("%v", err) == "username already exists" ||
		fmt.Sprintf("%v", err) == "duplicate key value violates unique constraint")
}
