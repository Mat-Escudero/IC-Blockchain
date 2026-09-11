package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

type Transaction struct {
	ID           string `json:"ID"`
	DeviceID     string `json:"DeviceID"`
	SensorType   string `json:"SensorType"`
	Value        string `json:"Value"`
	Timestamp    string `json:"Timestamp"`
	OwnerOrg     string `json:"OwnerOrg"`
	AccessPolicy string `json:"AccessPolicy"`
}

var ledger []Transaction
var mutex sync.Mutex

var isLeader bool

func main() {
	if os.Getenv("IS_LEADER") == "true" {
		isLeader = true
		fmt.Println("Node líder iniciado")
	} else {
		fmt.Println("Node validador iniciado")
	}

	http.HandleFunc("/transaction", handleTransaction)
	http.HandleFunc("/validate", handleValidate)
	http.HandleFunc("/getAll", handleGetAll)
	http.HandleFunc("/get", handleGetByID)
	http.HandleFunc("/reset", handleReset)

	http.ListenAndServe(":8000", nil)
}

func handleTransaction(w http.ResponseWriter, r *http.Request) {
	if !isLeader {
		http.Error(w, "Não sou líder", http.StatusForbidden)
		return
	}

	start := time.Now()

	var tx Transaction
	json.NewDecoder(r.Body).Decode(&tx)

	votes := 1

	nodes := []string{
		"http://node2:8000/validate",
		"http://node3:8000/validate",
	}

	for _, node := range nodes {
		resp, err := http.Post(node, "application/json", bytes.NewBuffer(mustJSON(tx)))
		if err == nil && resp.StatusCode == 200 {
			votes++
		}
	}

	if votes >= 2 {
		mutex.Lock()
		ledger = append(ledger, tx)
		mutex.Unlock()

		elapsed := time.Since(start)

		// 🔥 retorna tempo de confirmação
		response := map[string]interface{}{
			"status":  "CONFIRMED",
			"latency": elapsed.Milliseconds(),
		}

		json.NewEncoder(w).Encode(response)
	} else {
		w.Write([]byte("REJECTED"))
	}
}

func handleValidate(w http.ResponseWriter, r *http.Request) {
	time.Sleep(20 * time.Millisecond) // simula validação
	w.WriteHeader(200)
}

func mustJSON(v interface{}) []byte {
	data, _ := json.Marshal(v)
	return data
}

func handleGetAll(w http.ResponseWriter, r *http.Request) {
	mutex.Lock()
	defer mutex.Unlock()

	json.NewEncoder(w).Encode(ledger)
}

func handleGetByID(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	mutex.Lock()
	defer mutex.Unlock()

	for _, tx := range ledger {
		if tx.ID == id {
			json.NewEncoder(w).Encode(tx)
			return
		}
	}

	http.Error(w, "Not found", 404)
}

func handleReset(w http.ResponseWriter, r *http.Request) {
	if !isLeader {
		http.Error(w, "Apenas o líder pode resetar", http.StatusForbidden)
		return
	}

	mutex.Lock()
	defer mutex.Unlock()

	ledger = []Transaction{}

	w.Write([]byte("Ledger resetado com sucesso"))
}