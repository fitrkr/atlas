package commands

import (
	"context"
	"fmt"
	"github.com/fitrkr/atlas/internal/core/domain/exercise"
)

type ExerciseRelation interface {
	Add(ctx context.Context, exerciseID int) error
	Remove(ctx context.Context) error
}

type ExerciseBuilder struct {
	ctx        context.Context
	exerciseID *int
	relations  []ExerciseRelation
}

func NewExerciseBuilder(ctx context.Context, exerciseID int) *ExerciseBuilder {
	return &ExerciseBuilder{
		ctx:        ctx,
		exerciseID: &exerciseID,
		relations:  []ExerciseRelation{},
	}
}

func (b *ExerciseBuilder) WithAlias(add []exercise.Alias, remove []int) *ExerciseBuilder {
	b.relations = append(b.relations, &AliasRelation{
		ToAdd:    add,
		ToRemove: remove,
	})
	return b
}

func (b *ExerciseBuilder) WithMuscles(add []MuscleReq, remove []int) *ExerciseBuilder {
	b.relations = append(b.relations, &MuscleRelation{
		ToAdd:    add,
		ToRemove: remove,
	})
	return b
}

func (b *ExerciseBuilder) Execute() error {
	for _, relation := range b.relations {
		// Remove first (safe to call if empty)
		if err := relation.Remove(b.ctx); err != nil {
			return fmt.Errorf("failed to remove relation: %w", err)
		}

		if b.exerciseID != nil {
			if err := relation.Add(b.ctx, *b.exerciseID); err != nil {
				return fmt.Errorf("failed to add relation: %w", err)
			}
		}
	}

	return nil
}

// ---------- Relation Implementations ----------

type AliasRelation struct {
	ToAdd    []exercise.Alias
	ToRemove []int
}

func (r *AliasRelation) Add(ctx context.Context, exerciseID int) error {
	if len(r.ToAdd) == 0 {
		return nil
	}

	var aliases []exercise.Alias
	for _, i := range r.ToAdd {
		// Check if an alias exists with the same name
		if _, err := read.Exercise.Alias.GetByName(ctx, i.Name); err == nil {
			return fmt.Errorf("alias already exists")
		}
		alias, err := exercise.NewAlias(exerciseID, i.Name, i.LanguageCode)
		if err != nil {
			return fmt.Errorf("failed to create exercise alias: %w", err)
		}
		aliases = append(aliases, alias)
	}

	return write.Exercise.Alias.Add(ctx, aliases)
}

func (r *AliasRelation) Remove(ctx context.Context) error {
	if len(r.ToRemove) == 0 {
		return nil
	}
	return write.Exercise.Alias.Delete(ctx, r.ToRemove)
}

type MuscleReq struct {
	MuscleID   int    `json:"muscle_id"`
	Activation string `json:"activation"`
}

type MuscleRelation struct {
	ToAdd    []MuscleReq
	ToRemove []int
}

func (r *MuscleRelation) Add(ctx context.Context, exerciseID int) error {
	if len(r.ToAdd) == 0 {
		return nil
	}

	var muscles []exercise.ExerciseMuscle
	for _, req := range r.ToAdd {
		level, err := exercise.NewActivationLevel(req.Activation)
		if err != nil {
			return fmt.Errorf("failed to create activation level: %w", err)
		}

		muscle, err := exercise.NewExerciseMuscle(exerciseID, req.MuscleID, level.ToString())
		if err != nil {
			return fmt.Errorf("failed to create exercise muscle: %w", err)
		}
		muscles = append(muscles, muscle)
	}

	return write.Exercise.Muscle.Add(ctx, muscles)
}

func (r *MuscleRelation) Remove(ctx context.Context) error {
	if len(r.ToRemove) == 0 {
		return nil
	}
	return write.Exercise.Muscle.Delete(ctx, r.ToRemove)
}
