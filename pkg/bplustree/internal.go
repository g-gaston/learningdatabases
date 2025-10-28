package bplustree

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"iter"
)

/*
Internal node format
metadata 1 byte
parent pointer 8 bytes (uint64)
number of keys 2 bytes (uint16 - max 65535)
rightmost child pointer 8 bytes (uint64)
key+page tuples:
	pageNumber 8 bytes (uint64)
	key 16 bytes
*/

type (
	intTuples = uint16
)

const (
	internalNumTuplesSize = 2

	internalNodeHeaderSize = metadataSize + internalNumTuplesSize + pointerSize*2

	internalNumTuplesOffset = metadataSize + pointerSize
	rightmostPointerOffset  = metadataSize + pointerSize + internalNumTuplesSize
	firstTupleOffset        = internalNodeHeaderSize
	tupleSize               = keySize + pointerSize
)

func setRightMostPointer(n node, pointer intPage) {
	binary.BigEndian.PutUint64(n[rightmostPointerOffset:], pointer)
}

func rightmostPointer(n node) intPage {
	return binary.BigEndian.Uint64(n[rightmostPointerOffset : rightmostPointerOffset+pointerSize])
}

func internalFull(n node) bool {
	return internalTuples(n) == maxTuples(n)
}

func maxTuples(n node) intTuples {
	return intTuples((cap(n) - internalNodeHeaderSize) / tupleSize)
}

func internalTuples(n node) intTuples {
	return binary.BigEndian.Uint16(n[internalNumTuplesOffset : internalNumTuplesOffset+internalNumTuplesSize])
}

func setInternalTuples(n node, tuples intTuples) {
	binary.BigEndian.PutUint16(n[internalNumTuplesOffset:], tuples)
}

func insertInternal(n node, pointer intPage, key []byte) {
	if internalFull(n) {
		panic("internal node is full; split internal not implemented")
	}

	if internalTuples(n) > 0 {
		panic("inserting into non-empty internal node not implemented")
	}

	writeTuple(n, 0, pointer, key)
	setInternalTuples(n, 1)
}

func writeTuple(n node, i intTuples, pointer intPage, key []byte) {
	tupleOffset := tupleOffset(i)
	binary.BigEndian.PutUint64(n[tupleOffset:], pointer)
	keyInsertOffset := tupleOffset + pointerSize
	copy(n[keyInsertOffset:], key)
	// set a zero byte just after the key to ensure properly terminated keys
	n[keyInsertOffset+intTuples(len(key))] = 0
}

func insertTuple(n node, i intTuples, pointer intPage, key []byte) {
	if internalFull(n) {
		panic("internal node is full; split internal not implemented")
	}

	// shift all tuples to the right of the insert position by one tuple
	numOfTuplesToCopy := internalTuples(n) - i
	numOfBytesToCopy := numOfTuplesToCopy * tupleSize
	insertPos := tupleOffset(i)
	copy(n[insertPos+tupleSize:insertPos+tupleSize+numOfBytesToCopy], n[insertPos:insertPos+numOfBytesToCopy])
	// now copy new key and pointer
	writeTuple(n, i, pointer, key)
	// finally bump the tuple counter
	setInternalTuples(n, internalTuples(n)+1)
}

func readTuple(n node, i intTuples) (intPage, []byte) {
	pointerOffset := tupleOffset(i)
	keyOffset := pointerOffset + pointerSize
	return binary.BigEndian.Uint64(n[pointerOffset : pointerOffset+pointerSize]),
		trimNullBytes(n[keyOffset : keyOffset+keySize])
}

func readInternalKey(n node, i intTuples) []byte {
	keyOffset := tupleOffset(i) + pointerSize
	return trimNullBytes(n[keyOffset : keyOffset+keySize])
}

func readInternalPointer(n node, i intTuples) intPage {
	pointerOffset := tupleOffset(i)
	return binary.BigEndian.Uint64(n[pointerOffset : pointerOffset+pointerSize])
}

func tupleOffset(i intTuples) intTuples {
	return firstTupleOffset + tupleSize*i
}

func printInternal(n node) string {
	s := fmt.Sprintf("Internal with %d tuples [", internalTuples(n))
	for i := range internalTuples(n) {
		s += fmt.Sprintf("p: %d | k: %s | ", readInternalPointer(n, i), readInternalKey(n, i))
	}
	return s + fmt.Sprintf("p: %d]", +rightmostPointer(n))
}

func nextChild(n node, key []byte) intPage {
	tuple := tupleForChild(n, key)
	if tuple == internalTuples(n) {
		// if we went over, then the rightmost pointer is the child
		return rightmostPointer(n)
	} else {
		// if we didn't go over, then it's safe to use low and we just need its pointer
		return readInternalPointer(n, tuple)
	}
}

func tupleForChild(n node, key []byte) intTuples {
	// binary search
	low, high := intTuples(0), internalTuples(n)
	for low < high {
		middle := (low + high) / 2 // simplification of (h-l)/2 + h
		switch bytes.Compare(key, readInternalKey(n, middle)) {
		case 0:
			return middle + 1
		case 1:
			low = middle + 1
		case -1:
			high = middle
		}
	}

	return low
}

func propagateSplit(n node, separatorKey []byte, rightNodeID intPage) {
	tuple := tupleForChild(n, separatorKey)
	if tuple == internalTuples(n) {
		// If the insert point is the right most child, we just append a new tuple at the end
		// and update the rightmost pointer to the new right node
		insertTuple(n, tuple, rightmostPointer(n), separatorKey)
		setRightMostPointer(n, rightNodeID)
		return
	}

	rightKey := readInternalKey(n, tuple)
	rightKey = makeCopy(rightKey)
	leftPointer := readInternalPointer(n, tuple) // TODO: we can probably avoid this read by just writing the pointer directly
	fmt.Printf("State of node before split propagation: %s\n", printInternal(n))
	newTupleInsertionPoint := tuple + 1
	fmt.Printf("Inserting tuple %d with pointer %d and key %s\n", newTupleInsertionPoint, rightNodeID, rightKey)
	// It's vital to insert this before overwriting the tuple or else the rightKey values changes because the underlying array is modified
	insertTuple(n, newTupleInsertionPoint, rightNodeID, rightKey)
	fmt.Printf("State of node after new tuple (%d: %s) inserted in pos %d: %s\n", rightNodeID, rightKey, newTupleInsertionPoint, printInternal(n))
	fmt.Printf("Overwriting tuple %d with pointer %d and key %s\n", tuple, leftPointer, separatorKey)
	writeTuple(n, tuple, leftPointer, separatorKey)
}

func assertInternalInvariants(n node) error {
	if !n.internal() {
		return fmt.Errorf("node is not internal")
	}

	tuples := internalTuples(n)

	if tuples == 0 {
		return fmt.Errorf("internal node has no tuples")
	}

	if tuples > maxTuples(n) {
		return fmt.Errorf("internal node has too many tuples")
	}

	var prevKey []byte
	tupleNum := 0
	for key := range internalKeys(n) {
		if len(key) == 0 {
			return fmt.Errorf("internal node has empty key on tuple %d", tupleNum)
		}

		if prevKey != nil && bytes.Compare(prevKey, key) >= 0 {
			return fmt.Errorf("internal node keys are not sorted, found %s after %s", key, prevKey)
		}
		tupleNum++
		prevKey = key
	}

	return nil
}

func tuples(n node) iter.Seq2[intPage, []byte] {
	return func(yield func(intPage, []byte) bool) {
		for i := range internalTuples(n) {
			if !yield(readTuple(n, i)) {
				return
			}
		}
	}
}

func pointers(n node) iter.Seq[intPage] {
	return func(yield func(intPage) bool) {
		for i := range internalTuples(n) {
			if !yield(readInternalPointer(n, i)) {
				return
			}
		}
		yield(rightmostPointer(n))
	}
}

func internalKeys(n node) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for i := range internalTuples(n) {
			if !yield(readInternalKey(n, i)) {
				return
			}
		}
	}
}

func makeCopy(k []byte) []byte {
	c := make([]byte, len(k))
	copy(c, k)
	return c
}
