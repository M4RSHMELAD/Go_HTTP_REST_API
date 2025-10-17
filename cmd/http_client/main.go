package main

import (
	"awesomeProject1/pkg/models"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/brianvoe/gofakeit/v7"
	"io"
	"log"
	"net/http"
	"time"
)

const (
	serverURL         = "http://localhost:8080"
	weatherApiPath    = "/api/v1/weather/%s"
	contentTypeHeader = "Content-Type"
	contentTypeJSON   = "application/json"
	requestTimeout    = 5 * time.Second
	defaultCityName   = "moscow"
	defaultMinTemp    = -10
	defaultMaxTemp    = 40
)

var httpClient = &http.Client{
	Timeout: requestTimeout,
}

func getWeather(ctx context.Context, city string) (*models.Weather, error) {
	// Запрос контекстом
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		fmt.Sprintf("%s"+weatherApiPath, serverURL, city),
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("Создание GET запроса: %w", err)
	}

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Выполнение GET-запроса: %w", err)
	}
	defer func() {
		cerr := resp.Body.Close()
		if cerr != nil {
			log.Printf("Ошибка закрытия тела ответа: %v\n", cerr)
			return
		}
	}()
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Чтение тела ответа: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("получение данных о погоде (статус %d): %s", resp.StatusCode, string(body))
	}
	var weather models.Weather
	err = json.Unmarshal(body, &weather)
	if err != nil {
		return nil, fmt.Errorf("Декодирование JSON: %w", err)
	}
	return &weather, nil
}

func updateWeather(ctx context.Context, city string, weather *models.Weather) (*models.Weather, error) {
	jsonData, err := json.Marshal(weather)
	if err != nil {
		return nil, fmt.Errorf("Кодирование JSON: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, fmt.Sprintf("%s"+weatherApiPath, serverURL, city), bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("Создание PUT-запроса: %w", err)
	}
	req.Header.Set(contentTypeHeader, contentTypeJSON)

	// Выполняем запрос
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Выполнение PUT-запроса %w", err)
	}
	defer func() {
		cerr := resp.Body.Close()
		if cerr != nil {
			log.Printf("Ошибка закрытия тела ответа: %v\n", cerr)
			return
		}
	}()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Чтение тела ответа: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Обновление данных о погоде(статус %d): %s", resp.StatusCode, string(body))
	}

	var updateWeather models.Weather
	err = json.Unmarshal(body, &updateWeather)
	if err != nil {
		return nil, fmt.Errorf("Декодирование JSON: %w", err)
	}

	return &updateWeather, nil
}

func generateRandomWeather() *models.Weather {
	return &models.Weather{Temperature: gofakeit.Float64Range(defaultMinTemp, defaultMaxTemp)}
}

func main() {
	ctx := context.Background()

	log.Println("=== Тестирование API для работы с данными о погоде ===")
	log.Println()

	// 1.Получаем данные о погоде
	log.Printf("Получение данных о погоде для города %s\n", defaultCityName)
	log.Println("=================================================")

	weather, err := getWeather(ctx, defaultCityName)
	if err != nil {
		log.Printf("Ошибка: %v\n", err)
	}
	log.Printf("Данные о погоде для города %s: %+v\n", defaultCityName, weather)

	// 2. Обновляем данные о погоде
	log.Printf("Обновление данных о погоде для города: %s\n", defaultCityName)
	log.Println("=================================================")

	newWeather := generateRandomWeather()

	updatedWeather, err := updateWeather(ctx, defaultCityName, newWeather)
	if err != nil {
		log.Printf("Ошибка при обновлении погоды: %v\n", err)
		return
	}
	log.Printf("Данные о погоде обновлены: %+v\n", updatedWeather)

	// Получаем обновленные данные о погоде
	log.Printf("Получение обновленных данных о погоде для города: %s\n", defaultCityName)
	log.Println("=================================================")

	weather, err = getWeather(ctx, defaultCityName)
	if err != nil {
		log.Printf("Ошибка при получении погоды: %v\n", err)
		return
	}
	if weather == nil {
		log.Printf("Обновленные данные о погоде отсутствуют: %+v\n", weather)
		return
	}

	log.Printf("Данные о погоде получены: %+v\n", weather)
	log.Println("Тестирование завершено успешно !")
	log.Println("=================================================")
}
