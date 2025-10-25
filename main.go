package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/ArtemHvozdov/task-scheduler/internal/database"
)

var BOT_API_URL = "http://tg-game-bot:8080"

func main() {
	log.Println("Task sheduler started")

	dataDir := "/app/data"
	dataFile := "tg-game-bot.db"
	dbPath := fmt.Sprintf("%s/%s", dataDir, dataFile)

	db, err := database.NewDatabase(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDB(db)

	games, err := database.GetAllActiveGames()
    if err != nil {
        log.Printf("Failed to get active games: %v", err)
        return
    }

    now := time.Now().Unix()

	for _, game := range games {
		timeElapsed := now - game.TimeUpdateTask
		hasSummary, err := database.HasSummaryBeenSent(game.ID, game.CurrentTaskID)
		if err != nil {
			log.Printf("Failed to check summary for game %d, task %d: %v", game.ID, game.CurrentTaskID, err)
		}
		// timeElapsed >= 900 && timeElapsed < 1200 
		if timeElapsed >= 300 && timeElapsed < 700 && !hasSummary {
			// Отправляем HTTP запрос боту
				if err := callBotAPI("/api/create-summary", map[string]int64{
					"game_id": int64(game.ID),
					"task_id": int64(game.CurrentTaskID),
				}); err != nil {
					log.Printf("Failed to call create-summary: %v", err)
					continue
				}
		}
	}

}

func callBotAPI(endpoint string, payload map[string]int64) error {
    // Преобразуем payload в JSON
    jsonData, err := json.Marshal(payload)
    if err != nil {
        return fmt.Errorf("failed to marshal payload: %w", err)
    }

    // Отправляем POST запрос
    url := BOT_API_URL + endpoint
    resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonData))
    if err != nil {
        return fmt.Errorf("failed to send request: %w", err)
    }
    defer resp.Body.Close()

    // Проверяем статус ответа
    if resp.StatusCode != http.StatusOK {
        return fmt.Errorf("API returned status %d", resp.StatusCode)
    }

    log.Printf("Successfully called %s", endpoint)
    return nil
}
