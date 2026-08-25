package main

import "testing"

func TestGenerateRandomElements(t *testing.T) {
	t.Run("normal size", func(t *testing.T) {
		size := 100
		data := generateRandomElements(size)
		if len(data) != size {
			t.Errorf("expected length %d, got %d", size, len(data))
		}
		for _, v := range data {
			if v <= 0 {
				t.Errorf("expected positive values, got %d", v)
			}
		}
	})

	t.Run("zero size", func(t *testing.T) {
		data := generateRandomElements(0)
		if len(data) != 0 {
			t.Errorf("expected empty slice, got length %d", len(data))
		}
	})

	t.Run("negative size", func(t *testing.T) {
		data := generateRandomElements(-5)
		if len(data) != 0 {
			t.Errorf("expected empty slice, got length %d", len(data))
		}
	})
}

func TestMaximum(t *testing.T) {
	t.Run("normal slice", func(t *testing.T) {
		data := []int{3, 1, 4, 1, 5, 9, 2, 6}
		if got := maximum(data); got != 9 {
			t.Errorf("expected 9, got %d", got)
		}
	})

	t.Run("single element", func(t *testing.T) {
		data := []int{42}
		if got := maximum(data); got != 42 {
			t.Errorf("expected 42, got %d", got)
		}
	})

	t.Run("empty slice", func(t *testing.T) {
		data := []int{}
		if got := maximum(data); got != 0 {
			t.Errorf("expected 0 for empty slice, got %d", got)
		}
	})

	t.Run("nil slice", func(t *testing.T) {
		if got := maximum(nil); got != 0 {
			t.Errorf("expected 0 for nil slice, got %d", got)
		}
	})

	t.Run("all same values", func(t *testing.T) {
		data := []int{7, 7, 7, 7}
		if got := maximum(data); got != 7 {
			t.Errorf("expected 7, got %d", got)
		}
	})

	t.Run("max at beginning", func(t *testing.T) {
		data := []int{100, 10, 20, 5}
		if got := maximum(data); got != 100 {
			t.Errorf("expected 100, got %d", got)
		}
	})

	t.Run("max at end", func(t *testing.T) {
		data := []int{1, 2, 3, 99}
		if got := maximum(data); got != 99 {
			t.Errorf("expected 99, got %d", got)
		}
	})
}
