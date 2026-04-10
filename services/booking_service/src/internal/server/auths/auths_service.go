package auths

import (
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/body"
	"booking_service/src/internal/models/response"
	err "booking_service/src/internal/models/response/errors"
	"encoding/json"
	"log/slog"
	"net/http"

	"errors"
)

var (
	ErrorinvalidRole = errors.New("invalid role")
	ErrorEmailAlreadyTaken = errors.New("email already taken")
	ErrorInvalidCredentials = errors.New("invalid credentials")
	ErrorBadRequest = errors.New("bad request")
)

type ServiceAuth interface {
	DummyLogin(role string) (*models.Token, error)
	Register(body *body.RegisterBody) (*models.User, error)
	Login(body *body.LoginBody) (*models.Token, error)
}

type AuthApiService struct {
	lg *slog.Logger
	service ServiceAuth
}

func NewAuthApiService(lg *slog.Logger, service ServiceAuth) *AuthApiService {
	return &AuthApiService{
		lg: lg,
		service: service,
	}
}

// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя и возвращает его данные. Дополнительное задание — необязательно.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body body.RegisterBody true "Данные для регистрации"
// @Success 201 {object} models.User "Пользователь создан"
// @Failure 400 {object} errors.ErrorResponse "Неверный запрос или email уже занят"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /register [post]
func (a *AuthApiService) RegisterHandler(rw http.ResponseWriter, r *http.Request) {
	log := a.lg.With(slog.String("--OP--", "REGISTER_HANDLER"))
	
	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}


	rw.Header().Set("Content-Type", "application/json")

	var body body.RegisterBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Error("Error decoding request body", slog.String("error", err.Error()))
		responserr.Error_.Code = "400"
		responserr.Error_.Message = "Invalid request body"
		rw.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			log.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	user, err := a.service.Register(&body)
	if err != nil {
		switch err.Error() {
		case ErrorEmailAlreadyTaken.Error():
			log.Error("Email already taken", slog.String("email", body.Email))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Email already taken"
			rw.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				log.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		case ErrorinvalidRole.Error():
			log.Error("Invalid role", slog.String("role", body.Role))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid role"
			rw.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				log.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		case ErrorBadRequest.Error():
			log.Error("Invalid request body", slog.String("error", err.Error()))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid request body"
			rw.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				log.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		}

		log.Error("Error registering user", slog.String("error", err.Error()))
		rw.WriteHeader(http.StatusInternalServerError)
		internalresp.Error_.Message = err.Error()
		internalresp.Error_.Code = "500"
		if err := json.NewEncoder(rw).Encode(internalresp); err != nil {
			log.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	var resp response.InlineResponse201
	resp.User = user
	rw.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(rw).Encode(resp); err != nil {
		log.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Info("User registered", slog.Any("user", user))
}

// @Summary Авторизация по email и паролю
// @Description Авторизует пользователя по email и паролю, возвращает JWT. Дополнительное задание — необязательно.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body body.LoginBody true "Логин и пароль"
// @Success 200 {object} models.Token "Успешная авторизация"
// @Failure 401 {object} errors.ErrorResponse "Неверные учётные данные"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /login [post]
func (a *AuthApiService) LoginHandler(rw http.ResponseWriter, r *http.Request) {
	log := a.lg.With(slog.String("--OP--", "LOGIN_HANDLER"))

	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}


	rw.Header().Set("Content-Type", "application/json")

	var body body.LoginBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Error("Error decoding request body", slog.String("error", err.Error()))
		responserr.Error_.Code = "400"
		responserr.Error_.Message = "Invalid request body"
		rw.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			log.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	tocken, err := a.service.Login(&body)
	if err != nil {
		if err.Error() == ErrorInvalidCredentials.Error() {
			log.Error("Invalid credentials", slog.String("email", body.Email))
			responserr.Error_.Code = "401"
			responserr.Error_.Message = "Invalid credentials"
			rw.WriteHeader(http.StatusUnauthorized)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				log.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		}

		log.Error("Error logging in", slog.String("error", err.Error()))
		rw.WriteHeader(http.StatusInternalServerError)
		internalresp.Error_.Message = err.Error()
		internalresp.Error_.Code = "500"
		if err := json.NewEncoder(rw).Encode(internalresp); err != nil {
			log.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	http.SetCookie(rw, &http.Cookie{
		Name: "BearerAuth",
		Value: tocken.Token,
	})
	
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(rw).Encode(tocken); err != nil {
		log.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Info("User logged in", slog.Any("user", tocken))
}

// @Summary Получить тестовый JWT по роли
// @Description Выдаёт тестовый JWT для указанной роли (admin / user). Фиксированные UUID для каждой роли. Обязательный эндпоинт.
// @Tags Auth
// @Accept json
// @Produce json
// @Param role body body.DummyLoginBody true "Роль пользователя (admin или user)"
// @Success 200 {object} models.Token "Тестовый токен"
// @Failure 400 {object} errors.ErrorResponse "Недопустимое значение роли"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /dummyLogin [post]
func (a *AuthApiService) DummyLoginHandler(rw http.ResponseWriter, r *http.Request) {
	log := a.lg.With(slog.String("--OP--", "DUMMY_LOGIN_HANDLER"))
	
	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}


	rw.Header().Set("Content-Type", "application/json")

	var body body.DummyLoginBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		log.Error("Error decoding request body", slog.String("error", err.Error()))
		responserr.Error_.Code = "400"
		responserr.Error_.Message = "Invalid request body"
		rw.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			log.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	tocken, err := a.service.DummyLogin(body.Role)
	if err != nil {
		if err.Error() == ErrorinvalidRole.Error() {
			log.Error("Invalid role", slog.String("role", body.Role))
			
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid role"

			rw.Header().Set("Content-Type", "application/json")
			rw.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				log.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}

			return
		}
		
		log.Error("Internal server error", slog.String("error", err.Error()))

		internalresp.Error_.Code = "500"
		internalresp.Error_.Message = "Internal server error: " + err.Error()

		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			log.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
		}
		
		return
	}

	http.SetCookie(rw, &http.Cookie{
		Name: "BearerAuth",
		Value: tocken.Token,
	})
	
	rw.Header().Set("Content-Type", "application/json")
	rw.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(rw).Encode(tocken); err != nil {
		log.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Info("Dummy login successful", slog.String("role", body.Role))
}