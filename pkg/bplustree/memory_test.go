package bplustree_test

import (
	"fmt"
	"testing"

	"github.com/g-gaston/learningdatabases/pkg/bplustree"
	. "github.com/onsi/gomega"
)

type element struct {
	key   string
	value string
}

func TestInMemory(t *testing.T) {
	testCases := []struct {
		name           string
		numberElements int
	}{
		{
			name:           "happy path",
			numberElements: 10,
		},
		{
			name:           "max size node",
			numberElements: 85,
		},
		{
			name:           "max size with 2 leafs",
			numberElements: 127,
		},
		{
			name:           "max size with one internal and max leafs",
			numberElements: 7692,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			g := NewWithT(t)
			elements := make([]element, 0, tc.numberElements)
			tree := bplustree.NewInMemory()
			for i := range tc.numberElements {
				key := fmt.Sprintf("%d", i)
				value := fmt.Sprintf("%d-value", i)
				elements = append(elements, element{key: key, value: value})
				tree.Insert([]byte(key), []byte(value))
			}

			tree.Print()

			for _, e := range elements {
				value := tree.Find([]byte(e.key))
				g.Expect(value).NotTo(BeNil(), "should find item for key %s", e.key)
				g.Expect(string(value)).To(Equal(e.value), "value for key %s should match", e.key)
			}
		})
	}
}

/*
| p: 73 | k: 330 | p: 8 | k: 37   | p: 9  | k: 408
| p: 73 | k: 330 | p: 8 | k: 3339 | p: 74 | k: 378 | p: 9 | k: 408
*/
