package binary

import (
	"cmp"
	"fmt"
)

// SearchWithRecursion searches for a target value in a sorted list of values using recursion.
// Returns the index of the target value or -1 if not found.
func SearchWithRecursion[T cmp.Ordered](values []T, target T) int {
	if len(values) == 0 {
		return -1
	}
	middle := len(values) / 2
	switch cmp.Compare(target, values[middle]) {
	case 0:
		return middle
	case 1:
		if r := SearchWithRecursion(values[middle+1:], target); r == -1 {
			return -1
		} else {
			return middle + 1 + r
		}
	case -1:
		return SearchWithRecursion(values[:middle], target)
	}
	return -1
}

// SearchWithSubSlices searches for a target value in a sorted list of values.
// Returns the index of the target value or -1 if not found.
func SearchWithSubSlices[T cmp.Ordered](values []T, target T) int {
	pointer := 0
	for {
		if len(values) == 0 {
			return -1
		}
		middle := len(values) / 2
		switch cmp.Compare(target, values[middle]) {
		case 0:
			return middle + pointer
		case 1:
			values = values[middle+1:]
			pointer += middle + 1
		case -1:
			values = values[:middle]
		}
	}
}

func Search[T cmp.Ordered](values []T, target T) int {
	low, high := 0, len(values)
	for low < high {
		fmt.Println(low)
		middle := (low + high) / 2 // simplification of (h-l)/2 + h
		switch cmp.Compare(target, values[middle]) {
		case 0:
			return middle
		case 1:
			low = middle + 1
		case -1:
			high = middle
		}
	}
	fmt.Println("exit: ", low)
	return -1
}
