package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/fitrkr/atlas/internal/core/domain/exercise"
	"github.com/fitrkr/atlas/internal/core/ports"
)

type CreateAlias struct {
	Add []exercise.Alias `json:"add,omitempty"`
}

type CreateMuscle struct {
	Add []MuscleReq `json:"add,omitempty"`
}

type CreateExerciseCommand struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Position    string        `json:"position"`
	Aliases     *CreateAlias  `json:"aliases,omitempty"`
	Muscles     *CreateMuscle `json:"muscles,omitempty"`
}

type CreateExerciseResp struct {
	ID int
}

func (cmd *CreateExerciseCommand) Handle(ctx context.Context) (any, error) {
	// Check if exercise already exists
	if cmd.Name == "" {
		return nil, fmt.Errorf("name cannot be empty")
	}

	name := strings.TrimSpace(strings.ToLower(cmd.Name))
	if _, err := read.Exercise.GetByName(ctx, name); err == nil {
		return nil, ports.ErrDuplicateExercise
	}

	// Check if alias exists with the same name
	if _, err := read.Exercise.Alias.GetByName(ctx, name); err == nil {
		return nil, ports.ErrDuplicateExercise
	}

	// Validate body position
	position, err := exercise.NewBodyPosition(cmd.Position)
	if err != nil {
		return CreateExerciseResp{}, exercise.ErrInvalidPosition
	}

	// Create Exercise
	ex, err := exercise.New(name, cmd.Description, position.ToString())
	if err != nil {
		return CreateExerciseResp{}, fmt.Errorf("failed to create new exercise: %w", err)
	}

	// Add exercise to DB and get exercise back
	ex, err = write.Exercise.Add(ctx, ex)
	if err != nil {
		return CreateExerciseResp{}, fmt.Errorf("failed to insert exercise: %w", err)
	}

	if err = cmd.build(ctx, *ex.ID); err != nil {
		return CreateExerciseResp{}, fmt.Errorf("failed to create exercise relations: %w", err)
	}

	return CreateExerciseResp{ID: *ex.ID}, nil
}

func (cmd *CreateExerciseCommand) build(ctx context.Context, exerciseID int) error {
	builder := NewExerciseBuilder(ctx, exerciseID)

	if cmd.Aliases != nil {
		builder.WithAlias(cmd.Aliases.Add, nil)
	}

	if cmd.Muscles != nil {
		builder.WithMuscles(cmd.Muscles.Add, nil)
	}

	if err := builder.Execute(); err != nil {
		return err
	}

	return nil
}

func init() {
	register(&CreateExerciseCommand{})
}
