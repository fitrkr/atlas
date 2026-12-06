package postgres

import (
	"database/sql"

	"github.com/fitrkr/atlas/internal/core/ports"
)

type PostgresPortsProvider struct {
	db *sql.DB
}

func NewProvider(db *sql.DB) *PostgresPortsProvider {
	return &PostgresPortsProvider{db: db}
}

func (p *PostgresPortsProvider) CreatePorts() (ports.Read, ports.Write) {
	read := ports.Read{
		Exercise: ports.ExerciseReadGroup{
			ExerciseRead: newExerciseReader(p.db),
			Alias:        newExerciseAliasReader(p.db),
			Muscle:       newExerciseMuscleReader(p.db),
		},
		Muscle: newMuscleReader(p.db),
		View:   newViewReader(p.db),
	}
	write := ports.Write{
		Exercise: ports.ExerciseWriteGroup{
			ExerciseWrite: newExerciseWriter(p.db),
			Alias:         newExerciseAliasWriter(p.db),
			Muscle:        newExerciseMuscleWriter(p.db),
		},
		Muscle: newMuscleWriter(p.db),
		View:   newViewWriter(p.db),
	}

	return read, write
}
