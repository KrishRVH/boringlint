package rangefunc

import "iter" // want `import of iter is forbidden`

type localSeq func(func(string) bool) // want `iterator-shaped type`

type firstIntSeq func(func(int) bool) // want `iterator-shaped type`

type secondIntSeq func(func(int) bool) // want `iterator-shaped type`

type seqLike[T any] interface {
	~func(func(T) bool) // want `iterator-shaped type`
}

type sliceLike[T any] interface {
	~[]T
}

type namedSeqLike interface {
	firstIntSeq | secondIntSeq // want `iterator-shaped type` `iterator-shaped type`
}

type seqOrSlice interface {
	~func(func(int) bool) | ~[]int // want `iterator-shaped type`
}

type onlySeq interface {
	seqOrSlice            // want `contains an iterator-shaped term`
	~func(func(int) bool) // want `iterator-shaped type`
}

type onlySlice interface {
	seqOrSlice // want `contains an iterator-shaped term`
	~[]int
}

func yieldFunc(yield func(int) bool) { // want `iterator-shaped type`
	for index := 0; index < 3; index++ {
		if !yield(index) {
			return
		}
	}
}

func makeLocalSeq() localSeq { // want `iterator-shaped type`
	return nil
}

func makeIterSeq() iter.Seq[int] { // want `iterator-shaped type`
	return func(yield func(int) bool) {
		yield(1)
	}
}

func makeIterSeq2() iter.Seq2[string, int] { // want `iterator-shaped type`
	return func(yield func(string, int) bool) {
		yield("answer", 42)
	}
}

func emptySeq(yield func() bool) { // want `iterator-shaped type`
	yield()
}

type source struct{}

func (source) values(yield func(int) bool) { // want `iterator-shaped type`
	yield(1)
}

func rangeFunctions() {
	for value := range yieldFunc { // want `range over a function value`
		_ = value
	}
	for value := range makeLocalSeq() { // want `range over a function value`
		_ = value
	}
	for value := range makeIterSeq() { // want `range over a function value`
		_ = value
	}
	for key, value := range makeIterSeq2() { // want `range over a function value`
		_, _ = key, value
	}
	for range emptySeq { // want `range over a function value`
	}
	for value := range (source{}).values { // want `range over a function value`
		_ = value
	}
}

func rangeGenericFunction[S seqLike[int]](sequence S) { // want `iterator-shaped type`
	for value := range sequence { // want `range over a function value`
		_ = value
	}
}

func rangeAlias[S seqLike[int]](sequence S) { // want `iterator-shaped type`
	type alias = S
	for value := range alias(sequence) { // want `range over a function value`
		_ = value
	}
}

func rangeNamedUnion[S namedSeqLike](sequence S) { // want `iterator-shaped type`
	for value := range sequence { // want `range over a function value`
		_ = value
	}
}

func rangeIntersection[S onlySeq](sequence S) { // want `iterator-shaped type`
	for value := range sequence { // want `range over a function value`
		_ = value
	}
}

func allowedRanges[S sliceLike[int]](values S) {
	for index := range 3 {
		_ = index
	}
	for _, value := range values {
		_ = value
	}
	for key := range map[string]int{"answer": 42} {
		_ = key
	}
	channel := make(chan int)
	close(channel)
	for value := range channel {
		_ = value
	}
	for _, value := range "abc" {
		_ = value
	}
	array := [3]int{1, 2, 3}
	for _, value := range array {
		_ = value
	}
	for index := range &array {
		_ = index
	}
}

func allowedIntersection[S onlySlice](values S) {
	for _, value := range values {
		_ = value
	}
}
