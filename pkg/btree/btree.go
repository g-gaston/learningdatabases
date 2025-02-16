package btree

import (
	"bytes"
	"fmt"
	"slices"
)

type (
	Tree struct {
		degree      int
		maxChildren int
		minItems    int
		maxItems    int

		sizeItems    int
		sizeChildren int

		root *node
	}
	TreeOptions struct {
		// Degree is the minimum degree of the tree.
		Degree int
	}
)

func New(opts TreeOptions) *Tree {
	t := &Tree{
		degree: opts.Degree,
	}
	if t.degree == 0 {
		t.degree = 2
	}

	t.maxChildren = t.degree * 2
	t.minItems = t.degree - 1
	t.maxItems = t.maxChildren - 1
	t.sizeChildren = t.maxChildren + 1
	t.sizeItems = t.maxItems + 1

	t.root = t.newNode()

	return t
}

func (t *Tree) Find(key []byte) []byte {
	debug("searching %v", string(key))

	for n := t.root; n != nil; {
		p, found := n.find(key)
		if found {
			debug("found at node %v, position %d", n, p)
			return n.items[p].value
		}

		if n.leaf() {
			break
		}

		n = n.pointers[p]
		debug("going to pointer %d, which is node %v", p, n)
	}

	debug("run out of nodes")

	return nil
}

// Very expensive, only use for debugging
// TODO: make this only accessible from tests
func (t *Tree) TrueLen() int {
	return t.root.len()
}

func (t *Tree) Insert(key, value []byte) {
	i := &item{key: key, value: value}
	pushedItem, newNode := t.root.insert(t, i)
	if pushedItem == nil {
		return
	}

	// This is a root split
	// We create a new node containing the item that was pushed up (since it's the
	// separator between the two children) that will become the new root
	newRoot := t.newNode()
	newRoot.items = append(newRoot.items, pushedItem)
	// The current root becomes the left child
	newRoot.pointers = append(newRoot.pointers, t.root) // old root put in pointer[0]
	// The new node created and pushed up by the current root becomes the right child
	newRoot.pointers = append(newRoot.pointers, newNode) // the new node coming from the root splitting is put in pointer[1]

	// Finally just reassign the root
	t.root = newRoot
}

func (t *Tree) newNode() *node {
	return &node{
		items:    make([]*item, 0, t.sizeItems),
		pointers: make([]*node, 0, t.sizeChildren),
	}
}

type item struct {
	key   []byte
	value []byte
}

type node struct {
	items    []*item
	pointers []*node
}

func (n *node) insert(tree *Tree, item *item) (*item, *node) {
	n.assertInvariants(tree)
	defer n.assertInvariants(tree)

	p, found := n.find(item.key)
	// If the key already exists, we just override the value and return
	if found {
		n.items[p].value = item.value
		return nil, nil
	}

	if n.leaf() {
		// In leaf nodes we just insert the item in the right position
		n.items = slices.Insert(n.items, p, item)
	} else {
		// If it's an internal node, we pass it down since inserts only happen
		// and the leaf level
		pushedUpItem, newNode := n.pointers[p].insert(tree, item)
		// If the child node didn't have to split, nothing to do here
		if pushedUpItem == nil {
			return nil, nil
		}

		// If there was a split, we need to insert the item that pushed up
		// and the pointer for the newly created node.
		p, _ := n.find(pushedUpItem.key)
		n.items = slices.Insert(n.items, p, pushedUpItem)
		n.pointers = slices.Insert(n.pointers, p+1, newNode)
	}

	// If we haven't surpassed the max capacity, nothing else to do
	if len(n.items) <= tree.maxItems {
		return nil, nil
	}

	// If we are here we have overflowed, this is the difficult part, split the node
	newNode := tree.newNode()
	defer newNode.assertInvariants(tree)
	mid := len(n.items) / 2

	// Split the items down the middle, we keep the middle item out
	midItem := n.items[mid]
	// Assign the right side of the split to the new node
	newNode.items = append(newNode.items, n.items[mid+1:]...) // TODO: check is this is just a copy or we risk an allocation
	// Assign the left side of the split to the current node, no need to copy or append, just "cut" the slice
	n.items = n.items[:mid] // TODO: does this cause an allocation? ideally it should reuse the underlying array and just modify the internal len

	if !n.leaf() {
		// If it's not a leaf node, we need a similar process for the pointers
		split := len(n.pointers)/2 + 1

		// In this case we include the middle pointer in the right node
		newNode.pointers = append(newNode.pointers, n.pointers[split:]...)
		// Left side of pointers stay in current node
		n.pointers = n.pointers[:split]
	}

	// We return the middle item and the new node resulting from the split so our parent
	// can reference them.
	return midItem, newNode
}

func (n *node) leaf() bool {
	return len(n.pointers) == 0
}

func (n *node) find(key []byte) (int, bool) {
	// This is just basic binary search
	low, high := 0, len(n.items)
	for low < high {
		middle := (low + high) / 2 // simplification of (h-l)/2 + h
		switch bytes.Compare(key, n.items[middle].key) {
		case 0:
			return middle, true
		case 1:
			low = middle + 1
		case -1:
			high = middle
		}
	}
	return low, false
}

func (n *node) len() int {
	len := len(n.items)
	for _, p := range n.pointers {
		len += p.len()
	}

	return len
}

func (n *item) String() string {
	return fmt.Sprintf("(key: %s)", string(n.key))
}

func (n *node) String() string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "(i: [")
	for _, i := range n.items {
		fmt.Fprintf(&b, "%s, ", i.String())
	}
	fmt.Fprintf(&b, "], numP: %d)", len(n.pointers))
	return b.String()
}
