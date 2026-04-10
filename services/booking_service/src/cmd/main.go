package main

import (
	"booking_service/src/internal/app/auth"
	"booking_service/src/internal/app/booking"
	"booking_service/src/internal/app/room"
	"booking_service/src/internal/app/schedule"
	"booking_service/src/internal/app/slot"
	"booking_service/src/internal/server"
	"booking_service/src/internal/server/auths"
	"booking_service/src/internal/server/bookings"
	"booking_service/src/internal/server/rooms"
	"booking_service/src/internal/server/schedules"
	"booking_service/src/internal/server/slots"
	"booking_service/src/pkg/config"
	jwtgen "booking_service/src/pkg/jwt"
	"booking_service/src/pkg/sql"
	"booking_service/src/pkg/sql/postgres"
	"log/slog"
	"net/http"
	"os"
)

const (
	envLocal = "LOCAL"
	envDev   = "DEV"
	envProd  = "PROD"
)

// @title           Swagger Example API
// @version         3.0.3
// @description     This is a sample server.
// @host      localhost:8080
// @BasePath  /
func main() {
	logger := setupLogger(config.ReturnLevelLogger())

	logger.Info("---INIT SERVER---")

	confPostg, err := config.ReturnedDatabase()
	if err != nil {
		panic(err)
	}

	logger.Info("---CONNECT TO DATABASE: " + confPostg.DBName)
	postgDB, err := postgres.NewPostgresGorm(confPostg)
	if err != nil {
		panic(err)
	}

	serverAPI := initAPIServer(logger, postgDB, jwtgen.NewJwtAPI(([]byte("secret"))))

	mux := http.NewServeMux()
	mux.Handle("GET /_info", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	}))

	mux.HandleFunc("POST /dummyLogin", serverAPI.AuthApi.DummyLoginHandler)
	mux.HandleFunc("POST /register", serverAPI.AuthApi.RegisterHandler)
	mux.HandleFunc("POST /login", serverAPI.AuthApi.LoginHandler)
	
	mux.HandleFunc("POST /rooms/create", serverAPI.RoomsApi.CreateRoomHandler)
	mux.HandleFunc("GET /rooms/list", serverAPI.RoomsApi.ListRoomsHandler)

	mux.HandleFunc("POST /rooms/{roomId}/schedule/create", serverAPI.SchedulesApi.CreateScheduleHandler)
	
	mux.HandleFunc("GET /rooms/{roomId}/slots/list", serverAPI.SlotApi.ListSlotsHandler)

	mux.HandleFunc("POST /bookings/create", serverAPI.BookingApi.CreateBookingHandler)
	mux.HandleFunc("GET /bookings/list", serverAPI.BookingApi.ListAllBookingsHandler)
	mux.HandleFunc("GET /bookings/my", serverAPI.BookingApi.ListMyBookingsHandler)
	mux.HandleFunc("POST /bookings/{bookingId}/cancel", serverAPI.BookingApi.CancelBookingHandler)

	logger.Info("---INIT CONFIG SERVER---")
	servConf, err := config.RetuneServerConfig()
	if err != nil {
		panic(err)
	}

	logger.Info("---START SERVER: " + servConf.Host + ":" + servConf.Port)
	err = http.ListenAndServe(servConf.Host + ":" + servConf.Port, mux)
	if err != nil {
		panic(err)
	}
}


func initAPIServer(log *slog.Logger, dataBase sql.ServerRepository, jwtapi *jwtgen.JwtAPI) *server.APIServer {
	appAuth :=  auth.NewAuthAPP(log, dataBase, jwtapi)
	authServ := auths.NewAuthApiService(log, appAuth)
	
	appRooms := room.NewRoomsAPP(log, dataBase, jwtapi)
	roomServ := rooms.NewRoomsApiService(log, appRooms)

	appShedule := schedule.NewScheduleAPP(log, dataBase, jwtapi)
	sheduleServ := schedules.NewSchedulesApiService(log, appShedule)

	appSlot := slot.NewSlotsAPP(log, dataBase, dataBase, dataBase, jwtapi)
	slotServ := slots.NewSlotsApiService(log, appSlot)

	appBoking := booking.NewBookingApp(log, dataBase, dataBase,jwtapi)
	bookingServ := bookings.NewBookingsApiService(log, appBoking)
	
	return server.NewAPIServer(authServ, roomServ, sheduleServ, slotServ, bookingServ)
}


func setupLogger(env string) *slog.Logger {
	var logger *slog.Logger

	switch env {
	case envLocal:
		logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envDev:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	case envProd:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	default:
		logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	}

	return logger
}