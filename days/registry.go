package days

import (
	"sort"
)

// ProblemSolver is the interface each day solver must implement.
type ProblemSolver interface {
	Solve(input string) string
}

// factory type produces a fresh ProblemSolver for each run.
type factory func() ProblemSolver

var factories = map[int]factory{}

// Register registers a named solver factory. Typically called from a day's init().
func Register(name int, f func() ProblemSolver) {
	factories[name] = f
}

// Registered returns the sorted list of registered day names.
func Registered() []int {
	names := make([]int, 0, len(factories))
	for name := range factories {
		names = append(names, name)
	}
	sort.Ints(names)
	return names
}

// GetFactory returns the factory for a given registered name.
func GetFactory(name int) (func() ProblemSolver, bool) {
	f, ok := factories[name]
	return f, ok
}
