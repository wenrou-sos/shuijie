package observability

import (
	"encoding/json"
	"log"
	"time"
)

type Event struct {
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"`
	Entity string    `json:"entity"`
	Detail string    `json:"detail"`
}

func Log(kind, entity, detail string) {
	b, _ := json.Marshal(Event{At: time.Now().UTC(), Kind: kind, Entity: entity, Detail: detail})
	log.Print(string(b))
}
