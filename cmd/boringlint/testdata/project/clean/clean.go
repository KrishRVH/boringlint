package clean

func values() []int {
	return []int{1, 2, 3}
}

func use() {
	for range values() {
	}
}
