package genericmethod

import (
	"genericmethod/dependency"
	"math/rand/v2"
)

type embedded struct{ dependency.Box[int] }

func text(int) string { return "" }

func uses(box dependency.Box[int], wrapper embedded, random *rand.Rand) {
	_ = box.Map(text)                            // want "use of generic method Map"
	_ = box.Map[string](text)                    // want "use of generic method Map"
	_ = box.Map[string]                          // want "use of generic method Map"
	_ = dependency.Box[int].Map[string]          // want "use of generic method Map"
	_ = wrapper.Map[string]                      // want "use of generic method Map"
	_ = (func(func(int) string) string)(box.Map) // want "use of generic method Map"
	_ = random.N(10)                             // want "use of generic method N"
	_ = (*rand.Rand).N[int]                      // want "use of generic method N"
}

func allowed(box dependency.Box[int], random *rand.Rand) {
	_ = box.Value()
	_ = dependency.Map(1, text)
	_ = rand.N(10)
	_ = random.IntN(10)
}
