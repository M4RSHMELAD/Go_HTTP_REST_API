package main

import (
	"awesomeProject1/pkg/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/render"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	httpPort     = "8080"
	urlParamCity = "city"

	readHeaderTimeout = 5 * time.Second
	shutdownTimeout   = 10 * time.Second
)

func main() {
	storage := models.NewWeatherStorage()

	// Init router chi
	r := chi.NewRouter()

	// Add middleware
	r.Use(middleware.Logger)    // Logging start and end request
	r.Use(middleware.Recoverer) // Intercepting panic
	r.Use(middleware.Timeout(10 * time.Second))
	r.Use(render.SetContentType(render.ContentTypeJSON))

	// define route
	r.Route("/api/v1/weather", func(r chi.Router) {
		r.Get("/{city}", getWeatherHandler(storage))
		r.Put("/{city}", updateWeatherHandler(storage))
	})

	server := &http.Server{
		Addr:              net.JoinHostPort("localhost", httpPort),
		Handler:           r,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	go func() {
		log.Printf("HTTP server is run on port %s\n", httpPort)
		err := server.ListenAndServe()

		if err != nil && errors.Is(err, http.ErrServerClosed) {
			log.Printf("Error run server: %v\n", err)
		}
	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Server is stop")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	err := server.Shutdown(ctx)
	if err != nil {
		log.Printf("Error for stop server: %v\n", err)
	}

	log.Println("Server is stop")
}

func getWeatherHandler(storage *models.WeatherStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		city := chi.URLParam(r, urlParamCity)
		if city == "" {
			http.Error(w, "City parameter is require", http.StatusBadRequest)
			return
		}
		weather := storage.GetWeather(city)
		if weather == nil {
			http.Error(w, fmt.Sprintf("weather for city '%s' not found", city), http.StatusNotFound)
			return
		}
		render.JSON(w, r, weather)
	}
}

func updateWeatherHandler(storage *models.WeatherStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		city := chi.URLParam(r, urlParamCity)
		if city == "" {
			http.Error(w, "City parameter is required", http.StatusBadRequest)
			return
		}
		var weatherUpdate models.Weather
		if err := json.NewDecoder(r.Body).Decode(&weatherUpdate); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		weatherUpdate.City = city
		weatherUpdate.UpdateAt = time.Now()
		storage.UpdateWeather(&weatherUpdate)
		render.JSON(w, r, weatherUpdate)
	}
}
