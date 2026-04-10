package slot

import (
	"booking_service/src/internal/app/room"
	"booking_service/src/internal/app/schedule"
	"booking_service/src/internal/models"
	jwtgen "booking_service/src/pkg/jwt"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrorinvalidRole = errors.New("invalid role")
	ErrorRoomNotFound = errors.New("room not found")
)

const (
	user = "user"
	admin = "admin"
)

type SlotsRepository interface{
	SaveSlot(*models.Slot) error
	ListSlots(roomId string, dateTimeStart time.Time, dateTimeEnd time.Time) (*[]models.Slot, error)
	GetSlot(slotId string) (*models.Slot, error)
	SaveListSlots(*[]models.Slot) error
	ListSlotsNotBooked(roomId string, dateTimeStart time.Time, dateTimeEnd time.Time) (*[]models.Slot, error)
}

type SlotsAPP struct {
	lg *slog.Logger
	sr SlotsRepository
	sh schedule.ScheduleRepository
	rm room.RoomsRepository
	jwtApi *jwtgen.JwtAPI
}

func NewSlotsAPP(lg *slog.Logger, sr SlotsRepository, sh schedule.ScheduleRepository, rm room.RoomsRepository,jwtApi *jwtgen.JwtAPI) *SlotsAPP {
	return &SlotsAPP{
		lg: lg,
		sr: sr,
		sh: sh,
		rm: rm,
		jwtApi: jwtApi,
	}
}

func (s *SlotsAPP) ListSlots(roomId string, dateStr string, token string) (*[]models.Slot, error) {
	const op = "SLOTSAPP.LISTSLOTS"
	lg := s.lg.With(slog.String("OP", op))

	infTocken, err := s.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != admin && infTocken["role"].(string) != user {
		lg.Error(ErrorinvalidRole.Error(),  slog.String("role", infTocken["role"].(string)))
		return nil, ErrorinvalidRole
	}

	date, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		lg.Error("invalid date format", slog.String("date", dateStr))
		return nil, err
	}

	room, err := s.rm.GetRoom(roomId)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Error("Room not found", slog.String("room_id", roomId))
			return nil, ErrorRoomNotFound
		}
		lg.Error(err.Error())
		return nil, err
	}

	if room == nil {
		lg.Error("Room not found", slog.String("room_id", roomId))
		return nil, ErrorRoomNotFound
	}

	schedule, err := s.sh.GetSheduleRoom(roomId)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Error("Shedule not found", slog.String("room_id", roomId))
			return nil, ErrorRoomNotFound
		}
		lg.Error(err.Error())
		return nil, err
	}

	strtTime, err := time.Parse("15:04:00", schedule.StartTime)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	endTime, err := time.Parse("15:04:00", schedule.EndTime)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	resSlots := make([]models.Slot, 0, 100)

	dateTimeStart := time.Date(date.Year(), date.Month(), date.Day(), strtTime.Hour(), strtTime.Minute(), 0, 0, time.UTC)
	dateTimeEnd := time.Date(date.Year(), date.Month(), date.Day() + 8, endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)
	
	currSlots, err := s.sr.ListSlotsNotBooked(roomId, dateTimeStart, dateTimeEnd)
	if err != nil {
		if !strings.Contains(err.Error(), "record not found") {
			lg.Error(err.Error())
			return nil, err
		}
		
		lg.Error(err.Error())
		return nil, err
	}

	currStrtDate := dateTimeStart
	if currSlots != nil  {
		if len(*currSlots) > 0 {
			slts := *currSlots
			currStrtDate = slts[len(slts)-1].End
			resSlots = append(resSlots, slts...)
		}
	}

	if dateTimeEnd.Sub(currStrtDate).Minutes() < 30 {
		lg.Info("Slots list", slog.Any("slots", len(resSlots)))
		return &resSlots, nil
	}

	newSlots := make([]models.Slot, 0, 100)

	for !currStrtDate.After(dateTimeEnd) {
		currWeek := currStrtDate.Weekday()
		if int(currWeek) == 0 {
			currWeek = 7
		} 

		flag := false
		for _, wk := range schedule.DaysOfWeek {
			if wk == int32(currWeek) {
				flag = true
			}
		}

		if flag { 
			currTimeStart := time.Date(currStrtDate.Year(), currStrtDate.Month(), currStrtDate.Day(), strtTime.Hour(), strtTime.Minute(), 0, 0, time.UTC)
			currTimeEnd := time.Date(currStrtDate.Year(), currStrtDate.Month(), currStrtDate.Day(), endTime.Hour(), endTime.Minute(), 0, 0, time.UTC)

			for currTimeEnd.Sub(currTimeStart).Minutes() >= 30 {
				slot := models.Slot{
					Id: uuid.New().String(),
					RoomId: roomId,
					Start: currTimeStart,
					End: currTimeStart.Add(30 * time.Minute),
				}
				newSlots = append(newSlots, slot)

				currTimeStart = currTimeStart.Add(30 * time.Minute)
			}
		}
		
		currStrtDate = time.Date(currStrtDate.Year(), currStrtDate.Month(), currStrtDate.Day() + 1, strtTime.Hour(), strtTime.Minute(), 0, 0, time.UTC)
	}

	if err := s.sr.SaveListSlots(&newSlots); err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	resSlots = append(resSlots, newSlots...)

	lg.Info("Slots list", slog.Any("slots", len(resSlots)))
	return &resSlots, nil
}