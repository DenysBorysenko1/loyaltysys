package service

import (
	"errors"

	"gophermart/internal/authjwt"
	"gophermart/internal/repository"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo *repository.PostgresRepository
}

func NewAuthService(repo *repository.PostgresRepository) *AuthService {
	return &AuthService{repo: repo}
}

var ErrLoginTaken = errors.New("login already taken")

var ErrInvalidCredentials = errors.New("invalid credentials")

func (s *AuthService) Register(login, password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	id, err := s.repo.CreateUser(login, string(hash))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return "", ErrLoginTaken
		}
		return "", err
	}

	return authjwt.BuildJWTString(id)
}

func (s *AuthService) Login(login, password string) (string, error) {
	user, err := s.repo.GetUserByLogin(login)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", ErrInvalidCredentials
	}

	return authjwt.BuildJWTString(user.ID)
}
