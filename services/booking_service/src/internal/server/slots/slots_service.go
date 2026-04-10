package slots

import (
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/response"
	err "booking_service/src/internal/models/response/errors"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
)

var (
	ErrorinvalidRole = errors.New("invalid role")
	ErrorRoomNotFound = errors.New("room not found")
)

type ServiceSlots interface {
	ListSlots(roomId string, date string, token string) (*[]models.Slot, error)
}

type SlotsApiService struct {
	lg *slog.Logger
	service ServiceSlots
}

func NewSlotsApiService(lg *slog.Logger, service ServiceSlots) *SlotsApiService {
	return &SlotsApiService{
		lg:      lg,
		service: service,
		}
}

// @Summary Список доступных слотов по переговорке и дате
// @Description Возвращает свободные слоты для бронирования на указанную дату. Учитывает расписание и активные брони. Пустой список, если расписания нет.
// @Tags Slots
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param roomId path string true "Идентификатор переговорки" format(uuid)
// @Param date query string true "Дата в формате ISO 8601 (например: 2024-06-10)" format(date)
// @Success 200 {object} response.InlineResponse2001 "Список доступных слотов"
// @Failure 400 {object} errors.ErrorResponse "Отсутствует или некорректен параметр date"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 404 {object} errors.ErrorResponse "Переговорка не найдена"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /rooms/{roomId}/slots/list [get]
func (s *SlotsApiService) ListSlotsHandler(rw http.ResponseWriter, r *http.Request) {
	lg := s.lg.With(slog.String("--OP--", "LIST_SLOTS_HANDLER"))

	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}

	roomId := r.PathValue("roomId")
	if roomId == "" {
		lg.Error("RoomId is empty")
		responserr.Error_.Message = "RoomId is empty"
		responserr.Error_.Code = "400"
		rw.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

	date := r.URL.Query().Get("date")
	if date == "" {
		lg.Error("Date is empty")
		responserr.Error_.Message = "Date is empty"
		responserr.Error_.Code = "400"
		rw.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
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

	slots, err := s.service.ListSlots(roomId, date, parts[1])
	if err != nil {
		switch err.Error() {
		case ErrorRoomNotFound.Error():
			lg.Error("Room not found", slog.String("error", err.Error()))
			responserr.Error_.Code = "404"
			responserr.Error_.Message = "Room not found"
			rw.WriteHeader(http.StatusNotFound)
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

	var response response.InlineResponse2001
	response.Slots = *slots
	rw.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(rw).Encode(response); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	lg.Info("Slots listed", slog.String("roomId", roomId))
}