package btree_test

import (
	"fmt"
	"testing"

	"github.com/g-gaston/learningdatabases/pkg/btree"
	. "github.com/onsi/gomega"
)

func TestTreeInsert(t *testing.T) {
	testCases := []struct {
		name     string
		elements []element
	}{
		{
			name: "happy path",
			elements: []element{
				{
					key:   "1",
					value: "a",
				},
				{
					key:   "5",
					value: "b",
				},
				{
					key:   "3",
					value: "c",
				},
				{
					key:   "7",
					value: "d",
				},
				{
					key:   "10",
					value: "e",
				},
				{
					key:   "23",
					value: "f",
				},
				{
					key:   "90",
					value: "g",
				},
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			tree := btree.New(btree.TreeOptions{Degree: 2})

			for _, e := range tc.elements {
				tree.Insert([]byte(e.key), []byte(e.value))
			}

			for _, e := range tc.elements {
				value := tree.Find([]byte(e.key))
				g.Expect(value).NotTo(BeNil(), "should find item for key %s", e.key)
				g.Expect(string(value)).To(Equal(e.value), "value for key %s should match", e.key)
			}
		})
	}
}

func TestTreeInsertWithDifferentOrders(t *testing.T) {
	testCases := []struct {
		name           string
		degree         int
		numberElements int
	}{
		{
			name:           "degree 2",
			degree:         2,
			numberElements: 100,
		},
		{
			name:           "degree 3",
			degree:         3,
			numberElements: 500,
		},
		{
			name:           "degree 5",
			degree:         5,
			numberElements: 100000,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			tree := btree.New(btree.TreeOptions{Degree: tc.degree})

			elements := make([]element, 0, tc.numberElements)
			for i := range tc.numberElements {
				key := fmt.Sprintf("%d", i)
				value := fmt.Sprintf("%d-value", i)
				tree.Insert([]byte(key), []byte(value))
				elements = append(elements, element{key: key, value: value})
			}

			for _, e := range elements {
				value := tree.Find([]byte(e.key))
				g.Expect(value).NotTo(BeNil(), "should find item for key %s", e.key)
				g.Expect(string(value)).To(Equal(e.value), "value for key %s should match", e.key)
			}
		})
	}
}

func BenchmarkTreeInsert(b *testing.B) {
	testCases := []struct {
		degree   int
		elements int
	}{
		{
			degree:   2,
			elements: 100,
		},
		{
			degree:   3,
			elements: 500,
		},
		{
			degree:   4,
			elements: 1000,
		},
		{
			degree:   4,
			elements: 10000,
		},
		{
			degree:   64,
			elements: 100000,
		},
		{
			degree:   64,
			elements: 1000000,
		},
		{
			degree:   64,
			elements: 10000000,
		},
	}
	for _, tc := range testCases {
		b.Run(fmt.Sprintf("degree-%d-elements-%d", tc.degree, tc.elements), func(b *testing.B) {
			for range b.N {
				tree := btree.New(btree.TreeOptions{Degree: tc.degree})
				for i := range tc.elements {
					key := fmt.Sprintf("%d", i)
					value := fmt.Sprintf("%d-value", i)
					tree.Insert([]byte(key), []byte(value))
				}
			}
		})
	}
}

func BenchmarkTreeFind(b *testing.B) {
	testCases := []struct {
		degree   int
		elements int
	}{
		{
			degree:   64,
			elements: 100,
		},
		{
			degree:   64,
			elements: 500,
		},
		{
			degree:   64,
			elements: 1000,
		},
		{
			degree:   64,
			elements: 10000,
		},
		{
			degree:   64,
			elements: 100000,
		},
		{
			degree:   64,
			elements: 1000000,
		},
		{
			degree:   64,
			elements: 10000000,
		},
		{
			degree:   256,
			elements: 100000000,
		},
	}

	var valueF []byte
	for _, tc := range testCases {
		tree := btree.New(btree.TreeOptions{Degree: tc.degree})
		for i := range tc.elements {
			key := fmt.Sprintf("%d", i)
			value := fmt.Sprintf("%d-value", i)
			tree.Insert([]byte(key), []byte(value))
		}

		b.Run(fmt.Sprintf("degree-%d-elements-%d", tc.degree, tc.elements), func(b *testing.B) {
			for i := range b.N {
				key := []byte(fmt.Sprintf("%d", i))
				valueF = tree.Find(key)
			}
		})
	}
	b.Log(valueF)
}

type element struct {
	key   string
	value string
}
