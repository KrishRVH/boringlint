package dependency

type Box[T any] struct{}

func (Box[T]) Value() T {
	var value T
	return value
}

func (Box[T]) Map[U any](convert func(T) U) U { // want "generic method Map declares"
	var value T
	return convert(value)
}

func Map[T, U any](value T, convert func(T) U) U {
	return convert(value)
}
