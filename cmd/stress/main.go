package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

// TransferRequest represents a transfer request payload.
type TransferRequest struct {
	FromAccountID int64 `json:"from_account_id"`
	ToAccountID   int64 `json:"to_account_id"`
	Amount        int64 `json:"amount"`
}

func main() {
	// Test configuration
	const routines = 20      // Number of concurrent goroutines
	const amount int64 = 100 // Transfer amount in cents
	const fromID int64 = 1   // Source account ID (balance: 10000 cents)
	const toID int64 = 2     // Destination account ID

	fmt.Printf("Starting stress test: %d concurrent transfers of %d cents...\n", routines, amount)

	var wg sync.WaitGroup
	wg.Add(routines)

	start := time.Now()

	for i := 0; i < routines; i++ {
		go func() {
			defer wg.Done()
			sendRequest(fromID, toID, amount)
		}()
	}

	wg.Wait()
	duration := time.Since(start)

	fmt.Printf("\nTest finished in %s\n", duration)
	fmt.Println("Check the final balance via: GET http://localhost:8080/api/accounts/1")
	fmt.Println("Expected balance: 10000 - (SUCCESS_COUNT * 100)")
}

func sendRequest(from, to, amount int64) {
	url := "http://localhost:8080/api/transfers"
	payload := TransferRequest{
		FromAccountID: from,
		ToAccountID:   to,
		Amount:        amount,
	}

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		log.Printf("[ERROR] Failed to marshal JSON: %v\n", err)
		return
	}

	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		fmt.Printf("[ERROR] %v\n", err)
		return
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("[ERROR] Failed to read response body: %v\n", err)
		return
	}

	if resp.StatusCode == 200 {
		fmt.Printf("[SUCCESS] Transfer done. Status: %d\n", resp.StatusCode)
	} else {
		fmt.Printf("[FAIL] Status: %d, Body: %s\n", resp.StatusCode, string(body))
	}
}
