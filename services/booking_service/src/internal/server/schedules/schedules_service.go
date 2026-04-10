package schedules

import (
	"booking_service/src/internal/models"
	err"booking_service/src/internal/models/response/errors"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"errors"
)

var (
	ErrorRoomNotFound = errors.New("room not found")
	ErrorAlreadyShedule = errors.New("already shedule")
	ErrorDayofWeek = errors.New("day of week is not valid")
	ErrorNotTimeValid = errors.New("time is not valid")
	ErrorNotAdmin = errors.New("not admin")
)

type ServiceSchedules interface {
	CreateSchedule(roomId string, schedule models.Schedule, token string) (*models.Schedule, error)
}

type SchedulesApiService struct {
	lg      *slog.Logger
	service ServiceSchedules
}

func NewSchedulesApiService(lg *slog.Logger, service ServiceSchedules) *SchedulesApiService {
	return &SchedulesApiService{
		lg:      lg,
		service: service,
	}
}

// @Summary Создать расписание переговорки
// @Description Создаёт расписание для переговорки. Доступно только для admin. Можно создать только один раз. Длительность слота — 30 минут. Дни недели: 1=Пн, 7=Вс.
// @Tags Schedules
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param roomId path string true "Идентификатор переговорки" format(uuid)
// @Param request body models.Schedule true "Расписание"
// @Success 201 {object} models.Schedule "Расписание сохранено"
// @Failure 400 {object} errors.ErrorResponse "Неверный запрос (недопустимые дни недели)"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 403 {object} errors.ErrorResponse "Требуется роль admin"
// @Failure 404 {object} errors.ErrorResponse "Переговорка не найдена"
// @Failure 409 {object} errors.ErrorResponse "Расписание уже существует"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /rooms/{roomId}/schedule/create [post]
func (s *SchedulesApiService) CreateScheduleHandler(rw http.ResponseWriter, r *http.Request) {
	lg := s.lg.With(slog.String("--OP--", "CREATE_SCHEDULE_HANDLER"))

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

	var body models.Schedule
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

	shedule, err := s.service.CreateSchedule(roomId, body, parts[1])
	if err != nil {
		switch err.Error() {
		case ErrorNotAdmin.Error():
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
		case ErrorAlreadyShedule.Error():
			lg.Error("Shedule already exists", slog.String("error", err.Error()))
			responserr.Error_.Code = "409"
			responserr.Error_.Message = "Schedule already exists"
			rw.WriteHeader(http.StatusConflict)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				lg.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		case ErrorDayofWeek.Error():
			lg.Error("Invalid days of week", slog.String("error", err.Error()))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid days of week"
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				lg.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		case ErrorNotTimeValid.Error():
			lg.Error("Invalid time", slog.String("error", err.Error()))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid time"
			rw.WriteHeader(http.StatusBadRequest)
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

	rw.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(rw).Encode(shedule); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	lg.Info("Schedule created", slog.String("roomId", roomId))
}