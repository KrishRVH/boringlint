// Package typeset holds constraints whose type sets decide whether a type
// parameter is iterator-shaped.
package typeset

type ints interface {
	~func(func(int) bool) // want "iterator-shaped type"
}

type strings interface {
	~func(func(string) bool) // want "iterator-shaped type"
}

type intsOrSlice interface {
	~func(func(int) bool) | ~[]int // want "iterator-shaped type"
}

type intsOrMap interface {
	~func(func(int) bool) | ~map[string]int // want "iterator-shaped type"
}

type yield interface {
	~func(int) bool | ~func(string) bool
}

type keeper func(func(int) bool) // want "iterator-shaped type"

func (keeper) Keep(...int) {}

func union[T ints | strings]() {} // want "iterator-shaped type T"

func defined[T keeper]() {} // want "iterator-shaped type keeper"

func intersection[T interface { // want "iterator-shaped type T"
	intsOrSlice
	intsOrMap
}]() {
}

func withMethod[T interface { // want "iterator-shaped type T"
	ints
	Keep(...int)
}]() {
}

func yields[Y yield](func(Y)) {} // want "iterator-shaped type"

func exactBool[B bool](func(func(int) B)) {} // want "iterator-shaped type"

func mixedYield[Y yield | ~int](func(Y)) {}

func approximateBool[B ~bool](func(func(int) B)) {}

func mixed[T intsOrSlice]() {}

func mixedWithMethod[T interface {
	intsOrSlice
	Keep()
}]() {
}

func narrowedAway[T interface {
	intsOrSlice
	~[]int
}]() {
}

func empty[T interface {
	intsOrSlice
	~string
}]() {
}

func notComparable[T interface {
	ints
	comparable
}]() {
}

func unlimited[T any | ints]() {}

func unlimitedComparable[T interface {
	any | ints
	comparable
}]() {
}

func unlimitedBool[B interface {
	any | bool
	comparable
}](func(func(int) B)) {
}

func several[S, T ints]() {} // want "iterator-shaped type S" "iterator-shaped type T"

func methodsOnly[T interface{ Keep() }]() {}
