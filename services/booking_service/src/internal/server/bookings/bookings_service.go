package bookings

import (
	
	"booking_service/src/internal/models"
	"booking_service/src/internal/models/body"
	"booking_service/src/internal/models/response"
	err"booking_service/src/internal/models/response/errors"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"errors"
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

type ServiceBookings interface {
	CreateBooking(body *body.BookingsCreateBody, token string) (*models.Booking, error)
	ListBookingsPangination(pangin *body.Pagination, token string) (*[]models.Booking, error)
	ListMyBookings(token string) (*[]models.Booking, error)
	CancelBooking(bookingId string, token string) (*models.Booking, error)
}


type BookingsApiService struct {
	lg *slog.Logger
	service ServiceBookings
}

func NewBookingsApiService(lg *slog.Logger, service ServiceBookings) *BookingsApiService {
	return &BookingsApiService{
		lg: lg,
		service: service,
	}	
}


// @Summary Создать бронь на слот
// @Description Создаёт бронь на указанный слот. Доступно только для user. userId берётся из JWT. Не допускаются слоты в прошлом.
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body body.BookingsCreateBody true "Данные брони"
// @Success 201 {object} response.InlineResponse2013 "Бронь создана"
// @Failure 400 {object} errors.ErrorResponse "Слот в прошлом или некорректный slotId"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 403 {object} errors.ErrorResponse "Требуется роль user"
// @Failure 404 {object} errors.ErrorResponse "Слот не найден"
// @Failure 409 {object} errors.ErrorResponse "Слот уже занят"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /bookings/create [post]
func (b *BookingsApiService) CreateBookingHandler(rw http.ResponseWriter, r *http.Request) {
	lg := b.lg.With(slog.String("--OP--", "CREATE_BOOKING_HANDLER"))

	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}

	var body body.BookingsCreateBody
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

	booking, err := b.service.CreateBooking(&body, parts[1])
	if err != nil {
		switch err.Error() {
			case ErrorNotUser.Error():
				lg.Error("Not user", slog.String("error", err.Error()))
				responserr.Error_.Code = "403"
				responserr.Error_.Message = "Forbidden"
				rw.WriteHeader(http.StatusForbidden)
				if err := json.NewEncoder(rw).Encode(responserr); err != nil {
					lg.Error("Error encoding response", slog.String("error", err.Error()))
					http.Error(rw, "Internal server error", http.StatusInternalServerError)
					return
				}
				return
			case ErrorSlotNotFound.Error():
				lg.Error("Slot not found", slog.String("error", err.Error()))
				responserr.Error_.Code = "404"
				responserr.Error_.Message = "Slot not found"
				rw.WriteHeader(http.StatusNotFound)
				if err := json.NewEncoder(rw).Encode(responserr); err != nil {
					lg.Error("Error encoding response", slog.String("error", err.Error()))
					http.Error(rw, "Internal server error", http.StatusInternalServerError)
					return
				}
				return
			case ErrorAlreadyBooked.Error():
				lg.Error("Slot already booked", slog.String("error", err.Error()))
				responserr.Error_.Code = "409"
				responserr.Error_.Message = "Slot already booked"
				rw.WriteHeader(http.StatusConflict)
				if err := json.NewEncoder(rw).Encode(responserr); err != nil {
					lg.Error("Error encoding response", slog.String("error", err.Error()))
					http.Error(rw, "Internal server error", http.StatusInternalServerError)
					return
				}
				return
			case ErrorSlotTimeBeforeNow.Error():
				lg.Error("Slot time is in the past", slog.String("error", err.Error()))
				responserr.Error_.Code = "400"
				responserr.Error_.Message = "Slot time is in the past"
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

	var response response.InlineResponse2013
	response.Booking = booking
	rw.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(rw).Encode(response); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	lg.Info("Booking created", slog.Any("booking", booking.Id))
}

// @Summary Список всех броней с пагинацией
// @Description Возвращает все брони с поддержкой пагинации. Доступно только для admin.
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param page query int false "Номер страницы (по умолчанию 1)" default(1)
// @Param pageSize query int false "Количество записей на странице (по умолчанию 20, максимум 100)" default(20) minimum(1) maximum(100)
// @Success 200 {object} response.InlineResponse2002 "Список броней с пагинацией"
// @Failure 400 {object} errors.ErrorResponse "Некорректные параметры пагинации"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 403 {object} errors.ErrorResponse "Требуется роль admin"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /bookings/list [get]
func (b *BookingsApiService) ListAllBookingsHandler(rw http.ResponseWriter, r *http.Request) {
	lg := b.lg.With(slog.String("--OP--", "LIST_ALL_BOOKING_HANDLER"))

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

	pagin := &body.Pagination{
		Page: 1,
		PageSize: 20,
	}
	
	pagePath := r.URL.Query().Get("date")
	if len(pagePath) > 0 {
		pg, err := strconv.Atoi(pagePath)
		if err != nil {
			lg.Error("Invalid page parameter", slog.String("error", err.Error()))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid page parameter"
			rw.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				lg.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		}

		pagin.Page = int32(pg)
	}

	sizePath := r.URL.Query().Get("pageSize")
	if len(sizePath) > 0 {
		sz, err := strconv.Atoi(sizePath)
		if err != nil {
			lg.Error("Invalid page size parameter", slog.String("error", err.Error()))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid page size parameter"
			rw.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				lg.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
			return
		}

		if sz < 1 || sz > 100 {
			lg.Error("Invalid page size parameter", slog.String("param", sizePath))
			responserr.Error_.Code = "400"
			responserr.Error_.Message = "Invalid page size parameter"
			rw.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(rw).Encode(responserr); err != nil {
				lg.Error("Error encoding response", slog.String("error", err.Error()))
				http.Error(rw, "Internal server error", http.StatusInternalServerError)
				return
			}
		}

		pagin.PageSize =  int32(sz)
	}

	booking, err := b.service.ListBookingsPangination(pagin, parts[1])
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

	pagin.Total = int32(len(*booking))

	var resp response.InlineResponse2002
	resp.Bookings = *booking
	resp.Pagination = pagin

	rw.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(rw).Encode(resp); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	lg.Info("Bookings listed", slog.Any("bookings", pagin.Total))
}

// @Summary Список броней текущего пользователя
// @Description Возвращает брони пользователя, чей ID содержится в JWT. Только будущие брони (start >= now).
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Success 200 {object} response.InlineResponse2003 "Список броней текущего пользователя"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 403 {object} errors.ErrorResponse "Требуется роль user"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /bookings/my [get]
func (b *BookingsApiService) ListMyBookingsHandler(rw http.ResponseWriter, r *http.Request) { 
	lg := b.lg.With(slog.String("--OP--", "LIST_ALL_BOOKING_HANDLER"))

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

	booking, err := b.service.ListMyBookings(parts[1])
	if err != nil {
		switch err.Error() {
			case ErrorNotUser.Error():
				lg.Error("Not user", slog.String("error", err.Error()))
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

	var resp response.InlineResponse2003
	resp.Bookings = *booking
	if err := json.NewEncoder(rw).Encode(resp); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}
	
	lg.Info("Bookings listed", slog.Any("bookings", len(*booking)))
 }

// @Summary Отменить бронь
// @Description Отменяет бронь. Идемпотентна: повторный вызов на отменённой брони возвращает 200. Только своя бронь.
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param bookingId path string true "Идентификатор брони" format(uuid)
// @Success 200 {object} models.Booking "Бронь отменена (или уже отменена)"
// @Failure 401 {object} errors.ErrorResponse "Не авторизован"
// @Failure 403 {object} errors.ErrorResponse "Не своя бронь"
// @Failure 404 {object} errors.ErrorResponse "Бронь не найдена"
// @Failure 500 {object} errors.InternalErrorResponse "Внутренняя ошибка сервера"
// @Router /bookings/{bookingId}/cancel [post]
func (b *BookingsApiService) CancelBookingHandler(rw http.ResponseWriter, r *http.Request) {
	lg := b.lg.With(slog.String("--OP--", "CANCEL_BOOK_HANDLER"))

	var internalresp err.InternalErrorResponse
	internalresp.Error_ = &err.InternalErrorResponseError{}

	var responserr err.ErrorResponse
	responserr.Error_ = &err.ErrorResponseError{}


	rw.Header().Set("Content-Type", "application/json")

	bookingId := r.PathValue("bookingId")
	if bookingId == "" {
		lg.Error("No booking ID provided", slog.String("bookingId", bookingId))
		responserr.Error_.Message = "Invalid booking ID"
		responserr.Error_.Code = "400"
		rw.WriteHeader(http.StatusBadRequest)
		if err := json.NewEncoder(rw).Encode(responserr); err != nil {
			lg.Error("Error encoding response", slog.String("error", err.Error()))
			http.Error(rw, "Internal server error", http.StatusInternalServerError)
			return
		}
		return
	}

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

	booking, err := b.service.CancelBooking(bookingId, parts[1])
	if err != nil {
		switch err.Error() {
			case ErrorNotUser.Error():
				lg.Error("Not user", slog.String("error", err.Error()))
				responserr.Error_.Code = "401"
				responserr.Error_.Message = "Forbidden"
				rw.WriteHeader(http.StatusUnauthorized)
				if err := json.NewEncoder(rw).Encode(responserr); err != nil {
					lg.Error("Error encoding response", slog.String("error", err.Error()))
					http.Error(rw, "Internal server error", http.StatusInternalServerError)
					return
				}
				return
			case ErrorBookingNotFound.Error():
				lg.Error("Booking not found", slog.String("error", err.Error()))
				responserr.Error_.Code = "404"
				responserr.Error_.Message = "Booking not found"
				rw.WriteHeader(http.StatusNotFound)
				if err := json.NewEncoder(rw).Encode(responserr); err != nil {
					lg.Error("Error encoding response", slog.String("error", err.Error()))
					http.Error(rw, "Internal server error", http.StatusInternalServerError)
					return
				}
				return
			case ErrorNotBookingUser.Error():
				lg.Error("Not booking user", slog.String("error", err.Error()))
				responserr.Error_.Code = "403"
				responserr.Error_.Message = "Forbidden"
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

	rw.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(rw).Encode(booking); err != nil {
		lg.Error("Error encoding response", slog.String("error", err.Error()))
		http.Error(rw, "Internal server error", http.StatusInternalServerError)
		return
	}

	lg.Info("Booking canceled", slog.Any("booking", booking))
}