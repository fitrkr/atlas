package muscle_test

import (
	"errors"
	"testing"
	"time"

	"github.com/fitrkr/atlas/internal/core/domain/muscle"
)

func TestNew(t *testing.T) {
	tests := []struct {
		name      string
		inName    string
		inGroup   string
		wantName  string
		wantGroup string
		wantErr   error
	}{
		{"valid", "pectoralis major", "chest", "pectoralis major", "chest", nil},
		{"trims and lowercases the name", "  Pectoralis Major ", "chest", "pectoralis major", "chest", nil},
		{"normalizes the group", "biceps brachii", " Arms ", "biceps brachii", "arms", nil},
		{"empty name", "", "chest", "", "", muscle.ErrEmptyMuscle},
		{"blank name", "   ", "chest", "", "", muscle.ErrEmptyMuscle},
		{"unknown group", "biceps brachii", "wings", "", "", muscle.ErrInvalidMuscleGroup},
		{"empty group", "biceps brachii", "", "", "", muscle.ErrInvalidMuscleGroup},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := muscle.New(tc.inName, tc.inGroup)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("New(%q, %q) error = %v, want %v", tc.inName, tc.inGroup, err, tc.wantErr)
			}
			if tc.wantErr != nil {
				return
			}
			if got.Name != tc.wantName {
				t.Errorf("Name = %q, want %q", got.Name, tc.wantName)
			}
			if got.Group != tc.wantGroup {
				t.Errorf("Group = %q, want %q", got.Group, tc.wantGroup)
			}
			if got.ID != nil {
				t.Errorf("ID = %v, want nil before it is stored", *got.ID)
			}
			if got.CreatedAt.IsZero() || got.UpdatedAt.IsZero() {
				t.Error("CreatedAt and UpdatedAt must be set")
			}
		})
	}
}

func TestTouch(t *testing.T) {
	m, err := muscle.New("pectoralis major", "chest")
	if err != nil {
		t.Fatal(err)
	}
	m.UpdatedAt = time.Now().Add(-time.Hour)
	created := m.CreatedAt

	m.Touch()

	if !m.UpdatedAt.After(created.Add(-time.Minute)) {
		t.Errorf("UpdatedAt = %v, want a time close to now", m.UpdatedAt)
	}
	if !m.CreatedAt.Equal(created) {
		t.Error("Touch must not change CreatedAt")
	}
}

func TestMuscleGroup(t *testing.T) {
	groups := []string{"arms", "back", "chest", "core", "legs", "neck", "shoulders"}

	for _, name := range groups {
		t.Run(name, func(t *testing.T) {
			g, err := muscle.NewMuscleGroupType(name)
			if err != nil {
				t.Fatalf("NewMuscleGroupType(%q) error = %v", name, err)
			}
			if got := g.ToString(); got != name {
				t.Errorf("round trip = %q, want %q", got, name)
			}
		})
	}

	t.Run("ignores case and spaces", func(t *testing.T) {
		g, err := muscle.NewMuscleGroupType("  SHOULDERS ")
		if err != nil {
			t.Fatal(err)
		}
		if g != muscle.SHOULDERS {
			t.Errorf("got %v, want SHOULDERS", g)
		}
	})

	t.Run("rejects unknown", func(t *testing.T) {
		if _, err := muscle.NewMuscleGroupType("wings"); !errors.Is(err, muscle.ErrInvalidMuscleGroup) {
			t.Errorf("error = %v, want ErrInvalidMuscleGroup", err)
		}
	})

	t.Run("zero value has no name", func(t *testing.T) {
		var g muscle.MuscleGroup
		if got := g.ToString(); got != "" {
			t.Errorf("zero value ToString() = %q, want empty", got)
		}
	})
}
