// Package ports
package ports

type Write struct {
	Exercise ExerciseWriteGroup
	Muscle   MuscleWrite
	View     ViewWrite
}

type Read struct {
	Exercise ExerciseReadGroup
	Muscle   MuscleRead
	View     ViewRead
}

type ExerciseWriteGroup struct {
	ExerciseWrite
	Alias  ExerciseAliasWrite
	Muscle ExerciseMuscleWrite
}

type ExerciseReadGroup struct {
	ExerciseRead
	Alias  ExerciseAliasRead
	Muscle ExerciseMuscleRead
}
