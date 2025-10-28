package bplustree

import (
	"bytes"
	"fmt"
)

type Tree struct {
	rootID intPage
	pager  pager
}

func New(pager pager) *Tree {
	t := &Tree{
		pager: pager,
	}
	var root node
	root, t.rootID = newRoot(t.pager)
	root.setLeaf()
	return t
}

type pager interface {
	new() (node node, id intPage)
	read(id uint64) node
}

func (t *Tree) Insert(key, value []byte) {
	if len(key) > keySize {
		panic("key too big")
	}
	if len(value) > valueSize {
		panic("value too big")
	}
	defer func() {
		if err := t.assertInvariants(); err != nil {
			panic(fmt.Errorf("invariants violated while inserting [%s: %s]: %w", string(key), string(value), err))
		}
	}()

	root := t.pager.read(t.rootID)
	leaf, leafID := t.findLeaf(root, t.rootID, key)
	if leafFull(leaf) {
		fmt.Printf("Splitting leaf %d with parent %d: %s\n", leafID, leaf.parentPointer(), shortLeaf(leaf))
		t.splitAndInsert(leaf, key, value)
		return
	}

	insert(leaf, key, value)
}

func (t *Tree) assertInvariants() error {
	root := t.pager.read(t.rootID)
	if !root.root() {
		return fmt.Errorf("root is not root")
	}

	_, _, err := t.assertNodeInvariants(root, t.rootID)
	return err
}

func (t *Tree) assertNodeInvariants(n node, nID intPage) (minKey, maxKey []byte, err error) {
	if n.leaf() {
		if err := assertLeafInvariants(n); err != nil {
			return nil, nil, err
		}

		return minLeafKey(n), maxLeafKey(n), nil
	}

	if err := assertInternalInvariants(n); err != nil {
		fmt.Printf("Invalid internal node %d: %s\n", nID, printInternal(n))
		return nil, nil, err
	}

	var prevSepKey []byte

	for childID, sepKey := range tuples(n) {
		child := t.pager.read(childID)

		if child.parentPointer() != nID {
			return nil, nil, fmt.Errorf("child %d has parent pointer %d, but it should be %d", childID, child.parentPointer(), nID)
		}

		childMinKey, childMaxKey, err := t.assertNodeInvariants(child, childID)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid child %d: %w", childID, err)
		}

		// being n the tuple number, k the separator key and max and min the max and min keys of a child:

		// validate max[n] < kn
		if bytes.Compare(childMaxKey, sepKey) >= 0 {
			t.printInvalidParentChildRelationship(n, childID)
			return nil, nil, fmt.Errorf("validating max[n] < kn: child %d has max key %s which is equal or bigger than the separator key %s", childID, childMaxKey, sepKey)
		}

		// validate min[n] >= kn-1
		if prevSepKey != nil && bytes.Compare(childMinKey, prevSepKey) < 0 {
			t.printInvalidParentChildRelationship(n, childID)
			return nil, nil, fmt.Errorf("validating min[n] >= kn-1: child %d has min key %s, but previous separator key %s is bigger", childID, childMinKey, prevSepKey)
		}

		if minKey == nil {
			minKey = childMinKey
		}

		maxKey = childMaxKey
		prevSepKey = sepKey
	}

	return minKey, maxKey, nil
}

func (t *Tree) printInvalidParentChildRelationship(n node, childID intPage) {
	fmt.Printf("--- Invalid relationship with node %d ---\n", childID)
	fmt.Printf("Parent: %s\n", printInternal(n))
	for i := range pointers(n) {
		child := t.pager.read(i)
		fmt.Printf("Child %d: %s\n", i, shortLeaf(child))
		if childID == i {
			break
		}
	}
	fmt.Println("----------------------------")
}

func (t *Tree) splitAndInsert(node node, key, value []byte) {
	// initialize new leaf
	rightNode, rightNodeID := t.pager.new()
	rightNode.setLeaf()

	defer func() {
		fmt.Println("After split:")
		if !node.root() {
			fmt.Printf("Parent %s\n", printInternal(t.pager.read(node.parentPointer())))
		}
		fmt.Printf("Left %s\n", shortLeaf(node))
		fmt.Printf("Right %s\n", shortLeaf(rightNode))
		fmt.Println("")
	}()

	// copy the second half of the cells to the new leaf
	maxCells := maxCells(node)
	splitLeafBoundary := (maxCells + 1) / 2
	newLeafBegin, newLeafEnd := cellOffset(splitLeafBoundary), cellOffset(maxCells)
	copy(rightNode[firstCellOffset:], node[newLeafBegin:newLeafEnd])

	// set the number of cells in each leaf
	setLeafCells(node, splitLeafBoundary)
	setLeafCells(rightNode, maxCells-splitLeafBoundary)

	separatorKey := makeCopy(readKey(rightNode, 0))

	if node.root() {
		newRoot, newRootID := newRoot(t.pager)
		newRoot.setInternal()

		// rightmost child pointer = rightNodeID
		setRightMostPointer(newRoot, rightNodeID)
		// we are splitting the root so t.rootID is the left child
		// insert tuple -> (t.rootID, firstKey(rightNode))
		insertInternal(newRoot, t.rootID, separatorKey)

		// set new root after child relationships are set
		t.rootID = newRootID
		node.unsetRoot()

		// set parent pointers to new root
		node.setParentPointer(newRootID)
		rightNode.setParentPointer(newRootID)
	} else {
		// propagate split up
		parentPointer := node.parentPointer()
		rightNode.setParentPointer(parentPointer)

		parent := t.pager.read(parentPointer)
		if internalFull(parent) {
			panic(fmt.Sprintf("parent is full:\n%s", printInternal(parent)))
		}

		propagateSplit(parent, separatorKey, rightNodeID)
	}

	if bytes.Compare(key, separatorKey) < 0 {
		insert(node, key, value)
	} else {
		insert(rightNode, key, value)
	}

	// TODO: next steps
	// * define format for internal nodes
	// * implement propagate leaf split up
	// * implement define new root when the leaf node being split is the root
	// * implement insert new key-value in the leaf nodes we just split
	// * add panic when parent is full
	// -> once here we can test insertions for more than 85 elements
	// * implement splitting internal nodes and remove panic
	// -> once here we should be able to add "any" number of elements
}

func (t *Tree) findLeaf(n node, nID intPage, key []byte) (node, intPage) {
	if n.leaf() {
		return n, nID
	}

	childID := nextChild(n, key)

	child := t.pager.read(childID)
	if child.leaf() {
		return child, childID
	}
	return t.findLeaf(child, childID, key)
}

func (t *Tree) Find(key []byte) []byte {
	root := t.pager.read(t.rootID)
	leaf, _ := t.findLeaf(root, t.rootID, key)

	value, found := getValue(leaf, key)
	if !found {
		return nil
	}

	return value
}

func newRoot(pager pager) (root node, rootID intPage) {
	root, rootID = pager.new()
	root.setRoot()
	return root, rootID
}

func (t *Tree) Print() {
	root := t.pager.read(t.rootID)
	if root.leaf() {
		fmt.Println("Single node tree")
		fmt.Println(leafString(root))
		return
	}

	fmt.Printf("Root: %s\n", printInternal(root))
	t.printChildren(root)
}

func (t *Tree) printNode(n node, id intPage) {
	fmt.Printf("Node %d: ", id)
	if n.leaf() {
		fmt.Println(shortLeaf(n))
	} else {
		fmt.Println(printInternal(n))
		t.printChildren(n)
	}
}

func (t *Tree) printChildren(n node) {
	for childID := range pointers(n) {
		child := t.pager.read(childID)
		t.printNode(child, childID)
	}
}
