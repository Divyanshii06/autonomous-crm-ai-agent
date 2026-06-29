package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

// HealthCheck handles health check requests
func HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"service": "ApexFlow",
	})
}

// CRM data models
type CRMData struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`
	Metadata map[string]interface{} `json:"metadata"`
	Content  string                 `json:"content"`
}

// IngestCRMData handles incoming CRM data ingestion
func IngestCRMData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var crmData CRMData
	if err := json.NewDecoder(r.Body).Decode(&crmData); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("Received CRM data: ID=%s, Type=%s", crmData.ID, crmData.Type)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "ingested",
		"id":     crmData.ID,
		"message": "CRM data received and queued for processing",
	})
}

// GetCRMData retrieves stored CRM data
func GetCRMData(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"data":   []string{"Sample CRM data 1", "Sample CRM data 2"},
	})
}

// Vector models
type VectorData struct {
	ID       string    `json:"id"`
	Vector   []float64 `json:"vector"`
	Metadata map[string]interface{} `json:"metadata"`
}

// IndexVectors handles vector indexing requests
func IndexVectors(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var vectorData VectorData
	if err := json.NewDecoder(r.Body).Decode(&vectorData); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("Indexing vector: ID=%s, Dimensions=%d", vectorData.ID, len(vectorData.Vector))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "indexed",
		"id":     vectorData.ID,
		"message": "Vector indexed successfully in AI vector database",
	})
}

// SearchVectors handles vector similarity search
func SearchVectors(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	topK := r.URL.Query().Get("top_k")
	if topK == "" {
		topK = "10"
	}

	log.Printf("Searching vectors with query: %s, top_k: %s", query, topK)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"query":  query,
		"results": []map[string]interface{}{
			{
				"id":    "result_1",
				"score": 0.95,
				"data":  "Similar CRM record 1",
			},
			{
				"id":    "result_2",
				"score": 0.87,
				"data":  "Similar CRM record 2",
			},
		},
	})
}

// StreamEvent models
type StreamEvent struct {
	Topic     string                 `json:"topic"`
	Key       string                 `json:"key"`
	Value     map[string]interface{} `json:"value"`
	Timestamp int64                  `json:"timestamp"`
}

// ProduceEvent produces events to Kafka
func ProduceEvent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var event StreamEvent
	if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("Producing event to topic: %s, key: %s", event.Topic, event.Key)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "queued",
		"topic":  event.Topic,
		"message": "Event queued for streaming",
	})
}

// ConsumeEvents consumes events from Kafka
func ConsumeEvents(w http.ResponseWriter, r *http.Request) {
	topic := r.URL.Query().Get("topic")
	if topic == "" {
		topic = "default"
	}

	log.Printf("Consuming events from topic: %s", topic)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"topic":  topic,
		"events": []map[string]interface{}{
			{
				"key":       "event_1",
				"value":     map[string]string{"data": "event payload 1"},
				"timestamp": 1234567890,
			},
			{
				"key":       "event_2",
				"value":     map[string]string{"data": "event payload 2"},
				"timestamp": 1234567891,
			},
		},
	})
}
