package auth

import (
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/body"
	jwtgen "booking_service/src/pkg/jwt"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	user = "user"
	admin = "admin"
)

var (
	ErrorinvalidRole = errors.New("invalid role")
	ErrorEmailAlreadyTaken = errors.New("email already taken")
	ErrorInvalidCredentials = errors.New("invalid credentials")
	ErrorBadRequest = errors.New("bad request")
	adminUUID = uuid.New()
	userUUID  = uuid.New()
)

type AuthRepository interface {
	SaveUser(*models.User) error
	SavePassword(userId string, password string) error
	GetUserEmail(email string) (*models.User, error)
	GetUserPassword(userId string) (string, error)
}

type AuthAPP struct {
	lg *slog.Logger
	jwtApi *jwtgen.JwtAPI
	authrepo AuthRepository
}

func NewAuthAPP(lg *slog.Logger, authrepo AuthRepository, jwtApi *jwtgen.JwtAPI) *AuthAPP {
	return &AuthAPP{
		lg: lg,
		authrepo: authrepo,
		jwtApi: jwtApi,
	}
}

func (app *AuthAPP) DummyLogin(role string) (*models.Token, error) {
	const op = "AUTHAPP.DUMMYLOGIN"
	lg := app.lg.With(
		slog.String("OP", op),
	)

	durat := time.Minute * 10
	newUUID := ""
	email := ""

	switch role {
		case user:
			newUUID = userUUID.String()
			email = "user@mail.com"
		case admin:
			newUUID = adminUUID.String()
			email = "admin@mail.com"
		default:
			lg.Error(ErrorinvalidRole.Error(),  slog.String("role", role))
			return nil, ErrorinvalidRole
	}

	user := &models.User{
		Id: newUUID,
		Role: role,
		Email: email,
		CreatedAt: time.Now().UTC(),
	}
	
	if err := app.authrepo.SaveUser(user); err != nil {
		if !strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
			lg.Error("error while saving user", slog.String("ERROR: ", err.Error()))
			return nil, err
		}
	}

	token, err := app.jwtApi.NewTempTocken(newUUID, role, durat)
	if err != nil {
		lg.Error("error while creating token", slog.String("ERROR: ", err.Error()))
		return nil, err
	}
	
	return &models.Token{
		Token: token,
		}, nil
}

func (app *AuthAPP) Register(body *body.RegisterBody) (*models.User, error) {
	const op = "AUTHAPP.REGISTER"
	lg := app.lg.With(slog.String("OP", op))


	if body.Role != user && body.Role != admin {
		lg.Error(ErrorinvalidRole.Error(),  slog.String("role", body.Role))
		return nil, ErrorinvalidRole
	}

	if len(body.Password) == 0 || len(body.Email) == 0 {
		lg.Error(ErrorBadRequest.Error())
		return nil, ErrorBadRequest
	}

	user := &models.User{
		Id: uuid.New().String(),
		Role: body.Role,
		Email: body.Email,
		CreatedAt: time.Now().UTC(),
	}

	if err := app.authrepo.SaveUser(user); err != nil {
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
			lg.Error(ErrorEmailAlreadyTaken.Error(),  slog.String("email", body.Email))
			return nil, ErrorEmailAlreadyTaken
		}
		
		lg.Error("error while saving user", slog.String("ERROR: ", err.Error()))
		return nil, err
	}

	passHash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		lg.Error("error while hashing password", slog.String("ERROR: ", err.Error()))
		return nil, err
	}

	if err := app.authrepo.SavePassword(user.Id, string(passHash)); err != nil {
		if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
			lg.Error(ErrorEmailAlreadyTaken.Error(),  slog.String("email", body.Email))
			return nil, ErrorEmailAlreadyTaken
		}
		lg.Error("error while saving password", slog.String("ERROR: ", err.Error()))
		return nil, err
	}

	lg.Info("user created", slog.String("user", user.Id))
	return user, nil
}

func (app *AuthAPP) Login(body *body.LoginBody) (*models.Token, error) {
	const op = "AUTHAPP.LOGIN"
	lg := app.lg.With(slog.String("OP", op))

	if len(body.Password) == 0 || len(body.Email) == 0 {
		lg.Error(ErrorInvalidCredentials.Error())
		return nil, ErrorInvalidCredentials
	}

	user, err := app.authrepo.GetUserEmail(body.Email)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Error(ErrorInvalidCredentials.Error(),  slog.String("email", body.Email))
			return nil, ErrorInvalidCredentials
		}

		lg.Error("error while getting user", slog.String("ERROR: ", err.Error()))
		return nil, err
	}

	passHash, err := app.authrepo.GetUserPassword(user.Id)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Error(ErrorInvalidCredentials.Error(),  slog.String("email", body.Email))
			return nil, ErrorInvalidCredentials
		}
		lg.Error("error while getting password", slog.String("ERROR: ", err.Error()))
		return nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(passHash), []byte(body.Password)); err != nil {
		if err == bcrypt.ErrMismatchedHashAndPassword {
			lg.Error(ErrorInvalidCredentials.Error(),  slog.String("email", body.Email))
			return nil, ErrorInvalidCredentials
		}
		lg.Error("error while comparing password", slog.String("ERROR: ", err.Error()))
		return nil, err
	}

	durat := time.Minute * 20
	token, err := app.jwtApi.NewTempTocken(user.Id, user.Role, durat)
	if err != nil {
		lg.Error("error while creating token", slog.String("ERROR: ", err.Error()))
		return nil, err
	}

	lg.Info("user logged in", slog.String("user", user.Id))
	return &models.Token{
		Token: token,
		}, nil
}
