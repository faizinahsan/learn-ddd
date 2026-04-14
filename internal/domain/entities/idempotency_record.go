package entities

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type IdempotencyRecord struct {
	Id         uuid.UUID
	Key        string
	Request    string
	Response   string
	StatusCode int
	CreatedAt  time.Time
}

func NewIdempotencyRecord(key string, request string) *IdempotencyRecord {
	return &IdempotencyRecord{
		Id:        uuid.Must(uuid.NewV7()),
		Key:       key,
		Request:   request,
		CreatedAt: time.Now(),
	}
}

func (i *IdempotencyRecord) SetResponse(response string, statusCode int) {
	i.Response = response
	i.StatusCode = statusCode
}

func (i *IdempotencyRecord) UnmarshalResponse(v interface{}) error {
	return json.Unmarshal([]byte(i.Response), v)
}
