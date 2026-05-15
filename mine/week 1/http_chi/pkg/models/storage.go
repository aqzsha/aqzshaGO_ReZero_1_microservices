package models

import (
	"errors"
	"sync"
	"time"
)

type WeatherStorage struct {
	mu       sync.RWMutex
	weathers map[string]*Weather
}

func NewWeatherStorage() *WeatherStorage {
	return &WeatherStorage{
		weathers: map[string]*Weather{
			"almaty": {
				City:        "Almaty",
				Temperature: 18.0,
				UpdatedAt:   time.Now(),
			},
		},
	}
}

func (s *WeatherStorage) GetWeather(city string) (*Weather, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	w, ok := s.weathers[city]
	if !ok {
		return &Weather{}, errors.New("city not found")
	}

	return w, nil
}

func (s *WeatherStorage) SaveWeather(w *Weather) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.weathers[w.City] = w

	return nil
}
