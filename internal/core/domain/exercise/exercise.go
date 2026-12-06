// Package exercise
package exercise

import (
	"errors"
	"strings"
	"time"
)

var (
	ErrEmptyName        = errors.New("empty name")
	ErrEmptyExericiseID = errors.New("empty exercise id")
)

type Exercise struct {
	ID          *int              `json:"id"`
	Name        string            `json:"name"`
	Description *string           `json:"description"`
	Position    string            `json:"position"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	DeletedAt   *time.Time        `json:"deleted_at"`
	PurgeAt     *time.Time        `json:"purge_at"`
	Muscle      []*ExerciseMuscle `json:"muscle"`
	Alias       []*Alias          `json:"alias"`
}

func New(name, description, position string) (Exercise, error) {
	if name == "" {
		return Exercise{}, ErrEmptyName
	}
	return Exercise{
		Name:        strings.TrimSpace(strings.ToLower(name)),
		Description: &description,
		Position:    position,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}, nil
}

func (e *Exercise) Touch() {
	e.UpdatedAt = time.Now()
}
