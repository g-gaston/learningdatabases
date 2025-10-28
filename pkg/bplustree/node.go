package bplustree

import "encoding/binary"

// node format
// first we want one or more bytes to store metadata
// * some flags like the type of node (internal or leaf) and if it's a root
// * the number of elements, aka the number of keys in internal nodes and the number of cells in leaf nodes.
// * the rest is the actual data. which depends on the type of node
//
// if it's a leaf node, it's keys and values. storing key and value together makes it easier to think about it
// however, this probably means a less efficient use of the cache since we read the values while searching for keys
// in reality naturally sorted keys are also probably not the most optimal for the cache (assuming we are doing a binary search most of the time),
// but that's way to deep into the rabbit hole for now. the number of pairs we can fit depends on the size of the node and the size of the keys and values

// If it's an internal node, then it's keys and child pointers. For now let's assumed naturally sorted keys as well and first pointer then key.
// There is one more pointer than keys. It seems like this is usually stored in the header, but why is this?
//
// Do I need a pointer to the parent? It might help for splits.
//
// It's also important to define if keys and values have fixed sizes or not.
// For now let's assume they are fixed. For example, 16 bytes for key and 32 bytes for value.
// We can later expand to variable size value. Probably fixed size keys are fine.

type (
	node    []byte
	intPage = uint64
)

const (
	pointerSize         = 8
	nodeMetadataByte    = 0
	metadataSize        = 1
	parentPointerOffset = metadataSize
)

func (n node) leaf() bool {
	// if the first bit is 1, then it is a leaf
	return n[nodeMetadataByte]&(1<<7) != 0
}

func (n node) setLeaf() {
	n[nodeMetadataByte] |= 1 << 7
}

func (n node) internal() bool {
	return !n.leaf()
}

func (n node) setInternal() {
	n[nodeMetadataByte] &^= 1 << 7
}

func (n node) root() bool {
	// if the second bit is 1, then it is the root
	return n[nodeMetadataByte]&(1<<6) != 0
}

func (n node) setRoot() {
	n[nodeMetadataByte] |= 1 << 6
}

func (n node) unsetRoot() {
	n[nodeMetadataByte] &^= 1 << 6
}

func (n node) parentPointer() intPage {
	return binary.BigEndian.Uint64(n[parentPointerOffset : parentPointerOffset+pointerSize])
}

func (n node) setParentPointer(pointer intPage) {
	binary.BigEndian.PutUint64(n[parentPointerOffset:], pointer)
}
