//go:build go1.27

package rejected

type Box[T any] struct{}

func (Box[T]) Map[U any](convert func(T) U) U {
	var value T
	return convert(value)
}
