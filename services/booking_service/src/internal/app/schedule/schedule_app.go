package schedule

import (
	"booking_service/src/internal/models"
	jwtgen "booking_service/src/pkg/jwt"

	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrorRoomNotFound = errors.New("room not found")
	ErrorAlreadyShedule = errors.New("already shedule")
	ErrorDayofWeek = errors.New("day of week is not valid")
	ErrorNotTimeValid = errors.New("time is not valid")
	ErrorNotAdmin = errors.New("not admin")
)

const (
	user = "user"
	admin = "admin"
)

type ScheduleRepository interface{
	GetRoom(roodId string) (*models.Room, error)
	GetSheduleRoom(roomId string) (*models.Schedule, error)
	GetShedule(sheduleId string) (*models.Schedule, error)
	SaveShedule(*models.Schedule) error
}

type ScheduleAPP struct {
	lg *slog.Logger
	sr ScheduleRepository
	jwtApi *jwtgen.JwtAPI
}

func NewScheduleAPP(lg *slog.Logger, sr ScheduleRepository, jwtApi *jwtgen.JwtAPI) *ScheduleAPP {
	return &ScheduleAPP{
		lg: lg,
		sr: sr,
		jwtApi: jwtApi,
	}
}

func (s *ScheduleAPP) CreateSchedule(roomId string, schedule models.Schedule, token string) (*models.Schedule, error) {
	const op = "SHEDULEAPP.CREATEROOM"
	lg := s.lg.With(slog.String("OP", op))

	infTocken, err := s.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != admin {
		lg.Error(ErrorNotAdmin.Error())
		return nil, ErrorNotAdmin
	}

	room, err := s.sr.GetRoom(roomId)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if room.Id == "" {
		lg.Error(ErrorRoomNotFound.Error())
		return nil, ErrorRoomNotFound
	}

	shd, err := s.sr.GetSheduleRoom(roomId)
	if err != nil {
		//if !errors.Is(err, sql.ErrNoRows) { 
		//	lg.Error(err.Error())
		//	return nil, err
		//} 

		if !strings.Contains(err.Error(), "record not found") {
			lg.Error(err.Error())
			return nil, err
		}
	}

	if shd != nil {
		lg.Error(ErrorAlreadyShedule.Error())
		return nil, ErrorAlreadyShedule
	}

	if len(schedule.DaysOfWeek) == 0 || len(schedule.DaysOfWeek) > 7 {
		lg.Error(ErrorDayofWeek.Error())
		return nil, ErrorDayofWeek
	} 

	for _, day := range schedule.DaysOfWeek {
		if day < 1 || day > 7 {
			lg.Error(ErrorDayofWeek.Error())
			return nil, ErrorDayofWeek
		}
	}
 
	strtTime, err := time.Parse("15:04", schedule.StartTime)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	endTime, err := time.Parse("15:04", schedule.EndTime)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}
	
	if endTime.Before(strtTime) {
		lg.Error(ErrorNotTimeValid.Error())
		return nil, ErrorNotTimeValid
	}

	sheduUUID := uuid.New()
	
	schedule.Id = sheduUUID.String()

	if err := s.sr.SaveShedule(&schedule); err != nil {
		lg.Error(err.Error())
		return nil, err
	}
	

	lg.Info("schedule created", slog.String("schedule", schedule.Id))
	return &schedule, nil
}