package models

import (
	"errors"
	"time"
)

// CommandType дефинира допустимите типове команди.
type CommandType string

const (
	TypeSystem CommandType = "system"
	TypeUser   CommandType = "user"
)

// Command представлява единична команда във входния JSON файл.
type Command struct {
	Type    CommandType `json:"type"`
	Payload string      `json:"command"`
}

// ArchivedCommand представлява командата, след като бъде преместена в архивния файл.
type ArchivedCommand struct {
	Type       CommandType `json:"type"`
	Payload    string      `json:"command"`
	Status     string      `json:"status"`
	ExecutedAt time.Time   `json:"executed_at"`
}

// Validate проверява дали прочетената команда има валиден тип и съдържание.
func (c *Command) Validate() error {
	if c.Payload == "" {
		return errors.New("command payload is empty")
	}
	if c.Type != TypeSystem && c.Type != TypeUser {
		return errors.New("invalid command type: expected 'system' or 'user'")
	}
	return nil
}
