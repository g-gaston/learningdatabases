# Learning databases
This is my attempt at learning how databases work and documenting the process.

This doc is written in a curriculum style, only because I find that funny. This is not a well thought out program. I only have a very lose idea of what I want to do and I'll keep adding more entries as I learn more and decide what the next steps should be. If you are reading this after I finished, know that this is just what I did, not what you should do.

## Part 1: Core concepts

### Reading
* [Database Internals: A Deep Dive into How Distributed Data Systems Work](https://www.databass.dev/) by Alex Petrov

### Doing
You can do this at any point, but it's better if you first read the corresponding chapters of the book. I recommend you don't go too far into the book before starting to write some code. You probably won't really assimilate the concepts until you try to implement them.
1. Implement [binary search](https://en.wikipedia.org/wiki/Binary_search).
1. Implement a BST.
2. Implement an in memory B-Tree. Fixed page size, no slotted pages.
   1. https://web.stanford.edu/class/cs346/2015/notes/Blink.pdf
   2. https://pkg.go.dev/github.com/petar/GoLLRB/llrb
   3. https://github.com/google/btree
3. Implement a disk B+Tree. No slotted pages.
   1. https://carlosproal.com/ir/papers/p121-comer.pdf
   2. https://github.com/naqvijafar91/cuteDB/tree/master
   3. https://github.com/cockroachdb/pebble/blob/master/internal/manifest/btree.go
4. Add slotted pages to the B+Tree.
5. Add checksuming to the B+Tree.
6. Add background rebalacing to the B+Tree.
7. Add compression to the B+Tree.
8. Add background defragmentation to the B+Tree.
9.  Implement overflowing making the B+Tree a B*Tree??