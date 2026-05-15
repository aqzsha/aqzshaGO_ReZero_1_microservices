package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"

	"microservices_3_oleg_w1_http_chi/pkg/models"
	"net/http"
	"time"
)

const (
	httpPort     = "7878"
	urlParamCity = "city"

	// Таймауты для HTTP-сервера
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 15 * time.Second
	writeTimeout      = 15 * time.Second
	idleTimeout       = 60 * time.Second
	shutdownTimeout   = 10 * time.Second
	middlewareTimeout = 10 * time.Second
)

func setupRouter(storage *models.WeatherStorage) chi.Router {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(middlewareTimeout))
	r.Use(render.SetContentType(render.ContentTypeJSON))

	r.Route("/api/v1/weather", func(r chi.Router) {
		r.Get("/{city}", getWeatherHandler(storage))
		r.Put("/{city}", updateWeatherHandler(storage))
	})

	return r
}

func main() {
	storage := models.NewWeatherStorage()

	r := setupRouter(storage)

	server := &http.Server{
		Addr:              net.JoinHostPort("localhost", httpPort),
		Handler:           r,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	go func() {
		slog.Info("🚀 HTTP-сервер запущен на порту", "port", httpPort)
		listenErr := server.ListenAndServe()
		if listenErr != nil && !errors.Is(listenErr, http.ErrServerClosed) {
			slog.Error("X ошибка запуска сервера", "error", listenErr)
			cancel()
		}
	}()

	<-ctx.Done()
	slog.Info("O завершение работы сервера...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error(err.Error())
	}

	slog.Info("Сервер остановлено)")
}

func getWeatherHandler(storage *models.WeatherStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		city := chi.URLParam(r, urlParamCity)
		if city == "" {
			http.Error(w, fmt.Sprintf("parameter city required, err: %v", http.StatusText(http.StatusNotFound)), http.StatusNotFound)
			return
		}

		weather, err := storage.GetWeather(city)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to get weather: %v", http.StatusText(http.StatusNotFound)), http.StatusNotFound)
			return
		}

		render.JSON(w, r, weather)
	}
}

func updateWeatherHandler(storage *models.WeatherStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		city := chi.URLParam(r, urlParamCity)
		if city == "" {
			http.Error(w, fmt.Sprintf("parameter city required, err: %v", http.StatusText(http.StatusNotFound)), http.StatusNotFound)
			return
		}

		var weather models.Weather
		if err := json.NewDecoder(r.Body).Decode(&weather); err != nil {
			http.Error(w, fmt.Sprintf("failed to decode body: %v", http.StatusText(http.StatusInternalServerError)), http.StatusInternalServerError)
			return
		}

		weather.UpdatedAt = time.Now()
		weather.City = city

		err := storage.SaveWeather(&weather)
		if err != nil {
			http.Error(w, fmt.Sprintf("failed to save weather: %v", http.StatusText(http.StatusInternalServerError)), http.StatusInternalServerError)
			return
		}

		render.JSON(w, r, weather)
	}
}
