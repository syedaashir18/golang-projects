// Service layer: business logic (rules). Yahan HTTP ya SQL nahi hota.
package service

import (
	"errors"
	"time"

	"calculator-api/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrShortInput   = errors.New("username kam az kam 3 aur password 8 characters ka ho")
	ErrUserExists   = errors.New("user ban nahi saka, shayad username pehle se hai")
	ErrInvalidLogin = errors.New("username ya password ghalat hai")
)

// Claims: token ke andar user ID aur role
type Claims struct {
	UserID int64  `json:"user_id"`
	Role   string `json:"role"`
	jwt.RegisteredClaims
}

type AuthService struct {
	repo   *repository.Repository
	secret []byte
}

func NewAuth(repo *repository.Repository, secret string) *AuthService {
	return &AuthService{repo: repo, secret: []byte(secret)}
}

func (s *AuthService) Register(username, password string) error {
	if len(username) < 3 || len(password) < 8 {
		return ErrShortInput
	}
	// password kabhi seedha save nahi karte, hash karte hain
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := s.repo.CreateUser(username, string(hash)); err != nil {
		return ErrUserExists
	}
	return nil
}

// Login sahi ho to JWT token deta hai
func (s *AuthService) Login(username, password string) (string, error) {
	user, err := s.repo.FindUser(username)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return "", ErrInvalidLogin
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	})
	return token.SignedString(s.secret)
}

// VerifyToken token check karke user ki ID nikalta hai
func (s *AuthService) VerifyToken(tokenString string) (Claims, error) {
	var claims Claims
	_, err := jwt.ParseWithClaims(tokenString, &claims,
		func(t *jwt.Token) (any, error) { return s.secret, nil },
		jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil {
		return Claims{}, err
	}
	return claims, nil
}
