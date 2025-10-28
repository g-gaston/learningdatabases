package bplustree

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"iter"
)

/*
Leaf format
metadata 1 byte
parent pointer 8 bytes (uint64)
number of cells 2 bytes (uint16 - max 65535). This should be enough, with the classic 4kb pages we can't have more than 2k cells even if each key and value are 1 byte.
cells:
	key 16 bytes
	value 32 bytes
*/

// intCell is the type used to store the number of cells in a node.
type intCell = uint16

const (
	leafHeaderSize   = 11
	leafNumCellsSize = 2
	keySize          = 16
	valueSize        = 32

	firstCellOffset    = leafHeaderSize
	leafNumCellsOffset = metadataSize + pointerSize
	cellSize           = keySize + valueSize
)

func leafCells(n node) intCell {
	return binary.BigEndian.Uint16(n[leafNumCellsOffset : leafNumCellsOffset+leafNumCellsSize])
}

func setLeafCells(n node, numCells uint16) {
	binary.BigEndian.PutUint16(n[leafNumCellsOffset:leafNumCellsOffset+leafNumCellsSize], numCells)
}

func leafFull(n node) bool {
	return maxCells(n) == leafCells(n)
}

func maxCells(n node) intCell {
	return intCell((cap(n) - leafHeaderSize) / (cellSize))
}

func insert(n node, key, value []byte) {
	cellPosition, found := findInLeaf(n, key)
	if found {
		// since the key already exists we just need to update the value
		writeToCell(n, cellPosition, key, value)
		return
	}

	// first, shift all cells to the right of the insert position by one cell
	pageSize := leafCells(n)
	numOfCellsToCopy := pageSize - cellPosition
	numOfBytesToCopy := numOfCellsToCopy * cellSize
	insertPos := firstCellOffset + cellPosition*(cellSize)
	copy(n[insertPos+cellSize:], n[insertPos:insertPos+numOfBytesToCopy])
	// now copy new key and value
	writeToCell(n, cellPosition, key, value)
	// finally bump the cell counter
	setLeafCells(n, pageSize+1)
}

func writeToCell(n node, cellPosition intCell, key, value []byte) {
	insertPos := cellOffset(cellPosition)
	copy(n[insertPos:], key)
	// TODO: filling up with zeros using Repeat could be improved. Can we avoid instantiating new slices?
	// fill up the rest of the key with null bytes
	copy(n[insertPos+uint(len(key)):], bytes.Repeat([]byte{0}, keySize-len(key)))
	copy(n[insertPos+keySize:], value)
	// fill up the rest of the value with null bytes
	copy(n[insertPos+keySize+uint(len(value)):], bytes.Repeat([]byte{0}, valueSize-len(value)))
}

func findInLeaf(n node, key []byte) (intCell, bool) {
	low, high := intCell(0), leafCells(n)
	for low < high {
		middle := (low + high) / 2 // simplification of (h-l)/2 + h
		// TODO: reading they key by calculating the offset on each iteration could be optimized.
		switch bytes.Compare(key, readKey(n, intCell(middle))) {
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

func getValue(n node, key []byte) (value []byte, found bool) {
	position, found := findInLeaf(n, key)
	if !found {
		return nil, false
	}

	return readValue(n, position), true
}

func trimNullBytes(b []byte) []byte {
	nullIndex := bytes.IndexByte(b, 0)
	if nullIndex != -1 {
		return b[:nullIndex]
	} else {
		return b // no null found, return whole slice
	}
}

func leafString(n node) string {
	var b bytes.Buffer
	numCells := leafCells(n)
	fmt.Fprintf(&b, "numCells: %d\n", numCells)
	for key, value := range cells(n) {
		fmt.Fprintf(&b, "key: %s, value: %s\n", key, value)
	}
	return b.String()
}

func shortLeaf(n node) string {
	return fmt.Sprintf("Leaf with %d cells [%s - %s]", leafCells(n), readKey(n, 0), readKey(n, leafCells(n)-1))
}

func readCell(n node, i intCell) (key, value []byte) {
	pointer := cellOffset(i)
	key = trimNullBytes(n[pointer : pointer+keySize])
	value = trimNullBytes(n[pointer+keySize : pointer+cellSize])
	return key, value
}

func readKey(n node, i intCell) []byte {
	pointer := cellOffset(i)
	return trimNullBytes(n[pointer : pointer+keySize])
}

func readValue(n node, i intCell) []byte {
	pointer := cellOffset(i)
	return trimNullBytes(n[pointer+keySize : pointer+cellSize])
}

func cellOffset(i intCell) uint {
	return firstCellOffset + uint(i)*cellSize
}

func assertLeafInvariants(n node) error {
	if !n.leaf() {
		return fmt.Errorf("node is not a leaf")
	}
	if leafCells(n) > maxCells(n) {
		return fmt.Errorf("too many cells in leaf, have %d, max %d", leafCells(n), maxCells(n))
	}

	var prevKey []byte
	for key := range leafKeys(n) {
		if prevKey != nil && bytes.Compare(prevKey, key) >= 0 {
			return fmt.Errorf("leaf keys are not sorted, found %s after %s", key, prevKey)
		}
		prevKey = key
	}
	return nil
}

func cells(n node) iter.Seq2[[]byte, []byte] {
	return func(yield func([]byte, []byte) bool) {
		for i := range leafCells(n) {
			if !yield(readCell(n, i)) {
				return
			}
		}
	}
}

func leafKeys(n node) iter.Seq[[]byte] {
	return func(yield func([]byte) bool) {
		for i := range leafCells(n) {
			if !yield(readKey(n, i)) {
				return
			}
		}
	}
}

func minLeafKey(n node) []byte {
	return readKey(n, 0)
}

func maxLeafKey(n node) []byte {
	return readKey(n, leafCells(n)-1)
}
