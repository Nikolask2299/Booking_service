package room

import (
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/body"
	
	jwtgen "booking_service/src/pkg/jwt"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
)

var (
	ErrorNotAdmin = errors.New("not admin")
	ErrorinvalidRole = errors.New("invalid role")
)

const (
	user = "user"
	admin = "admin"
)

type RoomsRepository interface {
	SaveRoom(*models.Room) error
	ListRooms() (*[]models.Room, error)
	GetRoom(roomId string) (*models.Room, error)
}

type RoomsAPP struct {
	lg *slog.Logger
	roomsrepo RoomsRepository
	jwtApi *jwtgen.JwtAPI
}

func NewRoomsAPP(lg *slog.Logger, roomsrepo RoomsRepository, jwtApi *jwtgen.JwtAPI) *RoomsAPP {
	return &RoomsAPP{
		lg: lg,
		roomsrepo: roomsrepo,
		jwtApi: jwtApi,
	}
}

func (a *RoomsAPP) CreateRoom(body *body.RoomsCreateBody, token string) (*models.Room, error) {
	const op = "ROOMSAPP.CREATEROOM"
	lg := a.lg.With(slog.String("OP", op))

	infTocken, err := a.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != admin {
		lg.Error(ErrorNotAdmin.Error())
		return nil, ErrorNotAdmin
	}

	room := &models.Room{
		Id: uuid.New().String(),
		Name: body.Name,
		Description: body.Description,
		Capacity: body.Capacity,
		CreatedAt: time.Now(),
	}

	if err := a.roomsrepo.SaveRoom(room); err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	lg.Info("Room created: " + room.Name)
	return room, nil
}

func (a *RoomsAPP) ListRooms(token string) (*[]models.Room, error) {
	const op = "ROOMSAPP.LISTROOMS"
	lg := a.lg.With(slog.String("OP", op))

	infTocken, err := a.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != admin && infTocken["role"].(string) != user {
		lg.Error(ErrorinvalidRole.Error(),  slog.String("role", infTocken["role"].(string)))
		return nil, ErrorinvalidRole
	}

	rooms, err := a.roomsrepo.ListRooms()
	if err != nil {
		return rooms, nil
	}

	return rooms, nil
}