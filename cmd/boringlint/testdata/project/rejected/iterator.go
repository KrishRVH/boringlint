package rejected

import (
	"iter"

	"example.com/project/dependency"
)

type Alias = dependency.Sequence[int]

func values(yield func(int) bool) {
	yield(1)
}

func sequence() iter.Seq[int] {
	return values
}

func use[S dependency.Sequence[int]]() {
	for range sequence() {
	}
}
