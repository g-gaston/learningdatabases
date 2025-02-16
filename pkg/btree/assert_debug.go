//go:build debug
// +build debug

package btree

import "fmt"

func (n *node) assertInvariants(tree *Tree) {
	assert(len(n.items) <= tree.maxItems, "node should not have more that max items")
	assert(len(n.pointers) <= tree.maxChildren, "node should not have more that max children")
	if !n.leaf() {
		assert(len(n.items)+1 == len(n.pointers), "node should have items+1 children")
	}
}

func assert(invariant bool, invariantMsg string) {
	if !invariant {
		panic(invariantMsg)
	}
}

func debug(msg string, args ...any) {
	fmt.Printf(msg+"\n", args...)
}
