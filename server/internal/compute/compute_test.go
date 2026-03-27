package compute

import "testing"

// Тест перевіряє коректність паралельного підрахунку суми.
func TestParallelSum(t *testing.T) {
	numbers := []int32{1, 2, 3, 4, 5, -2}
	got := ParallelSum(numbers, 3)
	var want int64 = 13
	if got != want {
		t.Fatalf("ParallelSum mismatch: got=%d want=%d", got, want)
	}
}

// Тест перевіряє обробку порожнього масиву.
func TestParallelSumEmpty(t *testing.T) {
	got := ParallelSum([]int32{}, 4)
	if got != 0 {
		t.Fatalf("ParallelSum empty mismatch: got=%d want=0", got)
	}
}

