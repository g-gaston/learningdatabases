package bplustree

import (
	"testing"

	. "github.com/onsi/gomega"
)

func TestNode(t *testing.T) {
	t.Run("leaf", func(t *testing.T) {
		g := NewWithT(t)
		n := make(node, 100)
		n.setInternal()
		g.Expect(n.leaf()).To(BeFalse())
		n.setLeaf()
		g.Expect(n.leaf()).To(BeTrue())
		g.Expect(n.internal()).To(BeFalse())
	})

	t.Run("internal", func(t *testing.T) {
		g := NewWithT(t)
		n := make(node, 100)
		n.setLeaf()
		g.Expect(n.internal()).To(BeFalse())
		n.setInternal()
		g.Expect(n.internal()).To(BeTrue())
		g.Expect(n.leaf()).To(BeFalse())
	})

	t.Run("root", func(t *testing.T) {
		g := NewWithT(t)
		n := make(node, 100)
		g.Expect(n.root()).To(BeFalse())
		n.setRoot()
		g.Expect(n.root()).To(BeTrue())
		n.unsetRoot()
		g.Expect(n.root()).To(BeFalse())
	})
}
