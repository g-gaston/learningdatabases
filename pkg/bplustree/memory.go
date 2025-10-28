package bplustree

func NewInMemory() *Tree {
	return New(&inMemoryPager{nodeSize: 4096})
}

type inMemoryPager struct {
	nodeSize uint32
	nodes    []node
}

var _ pager = &inMemoryPager{}

func (p *inMemoryPager) new() (node node, id uint64) {
	id = uint64(len(p.nodes))
	node = make([]byte, p.nodeSize)
	p.nodes = append(p.nodes, node)
	return node, id
}

func (p *inMemoryPager) read(id uint64) node {
	return p.nodes[id]
}
