package rejected

import "math/rand/v2"

func random(source *rand.Rand) int {
	return source.N(10)
}
