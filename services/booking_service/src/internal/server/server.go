package server

import "net/http"


type BookingAPIService interface {
	CreateBookingHandler(rw http.ResponseWriter, r *http.Request)
	ListMyBookingsHandler(rw http.ResponseWriter, r *http.Request)
	ListAllBookingsHandler(rw http.ResponseWriter, r *http.Request) 
	CancelBookingHandler(rw http.ResponseWriter, r *http.Request)
}

type SlotAPIService interface {
	ListSlotsHandler(rw http.ResponseWriter, r *http.Request)
}

type AuthAPIService interface {
	DummyLoginHandler(rw http.ResponseWriter, r *http.Request)
	RegisterHandler(rw http.ResponseWriter, r *http.Request)
	LoginHandler(rw http.ResponseWriter, r *http.Request)
}

type SchedulesAPIService interface {
	CreateScheduleHandler(rw http.ResponseWriter, r *http.Request)
}

type RoomsAPIService interface {
	CreateRoomHandler(rw http.ResponseWriter, r *http.Request)
	ListRoomsHandler(rw http.ResponseWriter, r *http.Request)
}

type APIServer struct {
	AuthApi AuthAPIService
	RoomsApi RoomsAPIService
	SchedulesApi SchedulesAPIService
	SlotApi SlotAPIService
	BookingApi BookingAPIService
}

func NewAPIServer(auth AuthAPIService, rooms RoomsAPIService, shedules SchedulesAPIService, slots SlotAPIService, bookings BookingAPIService) *APIServer {
	return &APIServer{
		AuthApi: auth,
		RoomsApi: rooms,
		SchedulesApi: shedules,
		SlotApi: slots,
		BookingApi: bookings,
	}
}


