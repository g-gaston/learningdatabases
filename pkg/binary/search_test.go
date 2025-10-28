package binary_test

import (
	"testing"

	. "github.com/onsi/gomega"

	"github.com/g-gaston/learningdatabases/pkg/binary"
)

func TestSearchWithRecursion(t *testing.T) {
	for _, tc := range testCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(binary.SearchWithRecursion(tc.values, tc.target)).To(Equal(tc.expect))
		})
	}
}

func TestSearchWithSubSlices(t *testing.T) {
	for _, tc := range testCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(binary.SearchWithSubSlices(tc.values, tc.target)).To(Equal(tc.expect))
		})
	}
}

func TestSearch(t *testing.T) {
	for _, tc := range testCases() {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			g.Expect(binary.Search(tc.values, tc.target)).To(Equal(tc.expect))
		})
	}
}

func TestSearchExtra(t *testing.T) {
	g := NewWithT(t)
	values := []int{1, 2, 3, 4, 5, 7, 9, 10}
	target := 9
	g.Expect(binary.Search(values, target)).To(Equal(-1))
}

func testCases() []struct {
	name   string
	values []int
	target int
	expect int
} {
	return []struct {
		name   string
		values []int
		target int
		expect int
	}{
		{
			name:   "nil values",
			values: nil,
			target: 5,
			expect: -1,
		},
		{
			name:   "empty values",
			values: []int{},
			target: 5,
			expect: -1,
		},
		{
			name:   "2 values, no matching",
			values: []int{4, 6},
			target: 5,
			expect: -1,
		},
		{
			name:   "2 values, matching first",
			values: []int{4, 6},
			target: 4,
			expect: 0,
		},
		{
			name:   "2 values, matching second",
			values: []int{4, 6},
			target: 6,
			expect: 1,
		},
		{
			name:   "3 values, no matching",
			values: []int{4, 6, 10},
			target: 5,
			expect: -1,
		},
		{
			name:   "3 values, matching first",
			values: []int{4, 6, 10},
			target: 4,
			expect: 0,
		},
		{
			name:   "3 values, matching second",
			values: []int{4, 6, 10},
			target: 6,
			expect: 1,
		},
		{
			name:   "3 values, matching last",
			values: []int{4, 6, 10},
			target: 10,
			expect: 2,
		},
		{
			name:   "many values, no matching, target is bigger than max",
			values: []int{1, 2, 3, 4, 8, 10, 11, 12, 16, 17, 19},
			target: 20,
			expect: -1,
		},
		{
			name:   "many values, no matching, target is lower than max",
			values: []int{1, 2, 3, 4, 8, 10, 11, 12, 16, 17, 19},
			target: 0,
			expect: -1,
		},
		{
			name:   "many values, no matching, target is in a gap",
			values: []int{1, 2, 3, 4, 8, 10, 11, 12, 16, 17, 19},
			target: 14,
			expect: -1,
		},
		{
			name:   "many values, matching",
			values: []int{1, 2, 3, 4, 8, 10, 11, 12, 16, 17, 19},
			target: 16,
			expect: 8,
		},
	}
}
