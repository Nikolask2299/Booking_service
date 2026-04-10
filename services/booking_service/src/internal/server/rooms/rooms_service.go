package rooms

import (
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/body"
	"booking_service/src/internal/models/response"
	err"booking_service/src/internal/models/response/errors"
	"encoding/json"

	"log/slog"
	"net/http"
	"strings"
	"errors"
)

var (
	ErrorNotAdmin = errors.New("not admin")
	ErrorinvalidRole = errors.New("invalid role")
)

type RoomsService interface {
	CreateRoom(body *body.RoomsCreateBody, tocken string) (*models.Room, error)
	ListRooms(token string) (*[]models.Room, error)
}

type RoomsApiService struct {
	lg *slog.Logger
	service RoomsService
}

func NewRoomsApiService(log *slog.Logger, service RoomsService) *RoomsApiService {
	return &RoomsApiService{
		lg: log,
		service: service,
	}
}

// @Summary Создать переговорку
// @Description Создаёт новую переговорку. Доступно только для admin.
// @Tags Rooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body body.RoomsCreateBody true "Данные переговорки"
// @Success 201 {object} response.InlineResponse2011 "Переговорка создана"
// @Failure 400 {object} errors.ErrorResponse "Неверный запрос"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 403 {object} errors.ErrorResponse "Требуется роль admin"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /rooms/create [post]
func (rm *RoomsApiService) CreateRoomHandler(rw http.ResponseWriter, r *http.Request) {
	lg := rm.lg.With(slog.String("--OP--", "CREATE_ROOM_HANDLER"))

	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}

	var body body.RoomsCreateBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		lg.Error("error while decoding body", slog.Any("error", err))
		http.Error(rw, "Invalid request body", http.StatusBadRequest)
		return
	}

	rw.Header().Set("Content-Type", "application/json")

	tokenHeader := r.Header.Get("Authorization")
	if tokenHeader == "" {
		lg.Error("No token provided")
		responserr.Error_.Code = "401"
		responserr.Error_.Message = "Unauthorized"
		rw.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		
		return
	}

	parts := strings.Split(tokenHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		lg.Error("Invalid token format")
		responserr.Error_.Code = "401"
		responserr.Error_.Message = "Unauthorized"
		rw.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	room, err := rm.service.CreateRoom(&body, parts[1])
	if err != nil {
		if err.Error() == ErrorNotAdmin.Error() {
			lg.Error("Not admin", slog.String("error", err.Error()))

			responserr.Error_.Code = "403"
			responserr.Error_.Message = "Forbidden"
			rw.WriteHeader(http.StatusForbidden)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				lg.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}

			return
		}
		lg.Error("Internal server error", slog.String("error", err.Error()))

		internalresp.Error_.Message = "Internal server error: " + err.Error()
		internalresp.Error_.Code = "500"
		rw.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(rw).Encode(internalresp); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	var response response.InlineResponse2011
	response.Room = room
	rw.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(rw).Encode(response); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	lg.Info("Room created", slog.String("room_id", room.Id), slog.String("room_name", room.Name))
}

// @Summary Список переговорок
// @Description Возвращает список всех доступных переговорок. Доступно для admin и user.
// @Tags Rooms
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} response.InlineResponse200 "Список переговорок"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /rooms/list [get]
func (rm *RoomsApiService) ListRoomsHandler(rw http.ResponseWriter, r *http.Request) {
	lg := rm.lg.With(slog.String("--OP--", "LIST_ROOMS_HANDLER"))

	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}

	rw.Header().Set("Content-Type", "application/json")

	tokenHeader := r.Header.Get("Authorization")
	if tokenHeader == "" {
		lg.Error("No token provided")
		responserr.Error_.Code = "401"
		responserr.Error_.Message = "Unauthorized"
		rw.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		
		return
	}

	parts := strings.Split(tokenHeader, " ")
	if len(parts) != 2 || parts[0] != "Bearer" {
		lg.Error("Invalid token format")
		responserr.Error_.Code = "401"
		responserr.Error_.Message = "Unauthorized"
		rw.WriteHeader(http.StatusUnauthorized)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	rooms, err := rm.service.ListRooms(parts[1])
	if err != nil {
		if err.Error() == ErrorinvalidRole.Error() {
			lg.Error("Invalid role", slog.String("error", err.Error()))
			responserr.Error_.Code = "403"
			responserr.Error_.Message = "Forbidden"
			rw.WriteHeader(http.StatusForbidden)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				lg.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		}

		lg.Error("Internal server error", slog.String("error", err.Error()))
		responserr.Error_.Code = "500"
		responserr.Error_.Message = "Internal server error: " + err.Error()
		rw.WriteHeader(http.StatusInternalServerError)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}

		return
	}

	var response response.InlineResponse200
	response.Rooms = *rooms
	rw.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(rw).Encode(response); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	lg.Info("Rooms listed")
}