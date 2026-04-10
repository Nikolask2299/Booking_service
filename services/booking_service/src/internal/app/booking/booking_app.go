package booking

import (
	"booking_service/src/internal/app/slot"
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/body"
	jwtgen "booking_service/src/pkg/jwt"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrorNotUser = errors.New("not user")
	ErrorSlotNotFound = errors.New("slot not found")
	ErrorAlreadyBooked = errors.New("already booked")
	ErrorSlotTimeBeforeNow = errors.New("slot time before now")
	ErrorBookingNotFound = errors.New("booking not found")
	ErrorNotBookingUser = errors.New("not booking user")
	ErrorNotAdmin = errors.New("not admin")
)

const (
	active = "active"
	cancelled = "cancelled"
	user = "user"
	admin = "admin"
)


type BookingRepository interface {
	CreateBooking(booking *models.Booking) error
	UpdateBooking(booking *models.Booking) error
	GetBooking(bookingId string) (*models.Booking, error)
	GetBookingSlot(slotID string) (*models.Booking, error)
	GetListBookingsPagination(page int, size int) (*[]models.Booking, error)
	GetListBookingUser(userId string) (*[]models.Booking, error)
}

type BookingApp struct {
	lg *slog.Logger
	bookingRepo BookingRepository
	slotRepo slot.SlotsRepository
	jwtApi *jwtgen.JwtAPI
}

func NewBookingApp(lg *slog.Logger, bookingRepo BookingRepository, slotsRepo slot.SlotsRepository, jwnApi *jwtgen.JwtAPI) *BookingApp {
	return &BookingApp{
		lg: lg,
		bookingRepo: bookingRepo,
		slotRepo: slotsRepo,
		jwtApi: jwnApi,
	}
}

func (b *BookingApp) CreateBooking(body *body.BookingsCreateBody, token string) (*models.Booking, error) {
	const op = "BOOKINGAPP.CREATEBOOKING"
	lg := b.lg.With(slog.String("OP", op))

	infTocken, err := b.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != user {
		lg.Error(ErrorNotUser.Error())
		return nil, ErrorNotUser
	}

	userId := infTocken["uuid"].(string)

	slot, err := b.slotRepo.GetSlot(body.SlotId)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Error(err.Error())
			return nil, ErrorSlotNotFound
		}

		lg.Error(err.Error())
		return nil, err
	}

	if slot == nil || slot.Id == "" {
		lg.Error(ErrorSlotNotFound.Error())
		return nil, ErrorSlotNotFound
	}

	if slot.Start.Before(time.Now()) {
		lg.Error(ErrorSlotTimeBeforeNow.Error(), slog.String("slot time", slot.Start.String()))
		return nil, ErrorSlotTimeBeforeNow
	}

	booking, err := b.bookingRepo.GetBookingSlot(body.SlotId)
	if err != nil {
		if !strings.Contains(err.Error(), "record not found") {
			lg.Error(err.Error())
			return nil, err
		}
	}

	if booking != nil && booking.Id != "" {
		lg.Error(ErrorAlreadyBooked.Error())
		return nil, ErrorAlreadyBooked
	}

	conferLinck := ""
	if body.CreateConferenceLink {
		lg.Info("NOT SERVICE LINK")
	}

	booking = &models.Booking{
		Id: uuid.New().String(),
		SlotId: body.SlotId,
		Status: "active",
		UserId: userId,
		CreatedAt: time.Now().UTC(),
		ConferenceLink: conferLinck,
	}

	if err := b.bookingRepo.CreateBooking(booking); err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	lg.Info("Booking created: " + booking.Id)
	return booking, nil
}

func (b *BookingApp) ListBookingsPangination(pangin *body.Pagination, token string) (*[]models.Booking, error) {
	const op = "BOOKINGAPP.LISTBOOKINGSPANGINATION"
	lg := b.lg.With(slog.String("OP", op))

	infTocken, err := b.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != admin {
		lg.Error(ErrorNotAdmin.Error())
		return nil, ErrorNotAdmin
	}

	booking, err := b.bookingRepo.GetListBookingsPagination(int(pangin.Page), int(pangin.PageSize))
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Info("No bookings found")
			return nil, nil
		}

		lg.Error(err.Error())
		return nil, err
	}

	return booking, nil
}

func (b *BookingApp) ListMyBookings(token string) (*[]models.Booking, error) {
	const op = "BOOKINGAPP.LISTMYBOOKINGS"
	lg := b.lg.With(slog.String("OP", op))

	infTocken, err := b.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != user {
		lg.Error(ErrorNotAdmin.Error())
		return nil, ErrorNotAdmin
	}

	booking, err := b.bookingRepo.GetListBookingUser(infTocken["uuid"].(string))
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Info("No bookings found")
			return nil, nil
		}
		lg.Error(err.Error())
		return nil, err
	}

	lg.Info("Bookings found")
	return booking, nil
}


func (b *BookingApp) CancelBooking(bookingId string, token string) (*models.Booking, error) {
	const op = "BOOKINGAPP.CANCELBOOKING"
	lg := b.lg.With(slog.String("OP", op))

	infTocken, err := b.jwtApi.ParseTocken(token)
	if err != nil {
		lg.Error(err.Error())
		return nil, err
	}

	if infTocken["role"].(string) != user {
		lg.Error(ErrorNotAdmin.Error())
		return nil, ErrorNotAdmin
	}

	booking, err := b.bookingRepo.GetBooking(bookingId)
	if err != nil {
		if strings.Contains(err.Error(), "record not found") {
			lg.Info("No bookings found")
			return nil, ErrorBookingNotFound
		}
		lg.Error(err.Error())
		return nil, err
	}

	if booking.Status == cancelled {
		lg.Info("Booking already canceled: " + booking.Id)
		return booking, nil
	}

	if booking.UserId != infTocken["uuid"].(string) {
		lg.Error(ErrorNotBookingUser.Error())
		return nil, ErrorNotBookingUser
	}

	booking.Status = cancelled
	if err := b.bookingRepo.UpdateBooking(booking); err != nil {
		lg.Error(err.Error())
		return nil, err
	}
	
	lg.Info("Booking canceled: " + booking.Id)
	return booking, nil
}