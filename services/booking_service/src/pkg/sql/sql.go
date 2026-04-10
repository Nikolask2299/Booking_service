package sql

import (
	"booking_service/src/internal/app/auth"
	"booking_service/src/internal/app/booking"
	"booking_service/src/internal/app/room"
	"booking_service/src/internal/app/schedule"
	"booking_service/src/internal/app/slot"
)

type ServerRepository interface {
	auth.AuthRepository
	room.RoomsRepository
	schedule.ScheduleRepository
	slot.SlotsRepository
	booking.BookingRepository
}