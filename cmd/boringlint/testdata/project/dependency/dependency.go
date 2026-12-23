package dependency

type Sequence[T any] interface {
	~func(func(T) bool)
}
