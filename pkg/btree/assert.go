//go:build !debug
// +build !debug

package btree

func (n *node) assertInvariants(_ *Tree) {}

func debug(_ string, _ ...any) {}
