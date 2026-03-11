package avltree

import (
	"bytes"
	"sync"
)

var nodePool = pool[*node]{
	New: func() *node {
		return &node{}
	},
}

func nodeGet() *node {
	return nodePool.Get()
}

func nodePut(n *node) {
	*n = node{}
	nodePool.Put(n)
}

func PreAlloc(count int) {
	n := make([]node, count)
	for i := range n {
		nodePool.Put(&n[i])
	}
}

type node struct {
	key []byte
	value []byte
	height int
	left *node
	right *node
}

type AVLTree struct {
	root *node
}

func height(n *node) int {
	if n == nil {
		return -1
	}
	return n.height
}

func updateHeight(n *node, updateChildren bool) {
	if n == nil {
		return
	}
	if updateChildren {
		updateHeight(n.left, false)
		updateHeight(n.right, false)
	}
	lHeight, rHeight := height(n.left), height(n.right)
	n.height = max(lHeight, rHeight) + 1
}

func swap[T any](a, b T) (T, T) {
	return b, a
}

func leftRot(n *node) {
	n.key, n.right.key = swap(n.key, n.right.key)
	n.value, n.right.value = swap(n.value, n.right.value)
	n.left, n.right = swap(n.left, n.right)
	n.left.left, n.left.right = swap(n.left.left, n.left.right)
	n.left.left, n.right = swap(n.left.left, n.right)
}

func rightRot(n *node) {
	n.key, n.left.key = swap(n.key, n.left.key)
	n.value, n.left.value = swap(n.value, n.left.value)
	n.left, n.right = swap(n.left, n.right)
	n.right.left, n.right.right = swap(n.right.left, n.right.right)
	n.left, n.right.right = swap(n.left, n.right.right)
}

func updateHeightAndRotateIfNeeded(n *node) {
	if n == nil {
		return
	}
	lHeight, rHeight := height(n.left), height(n.right)
	lHeight++
	rHeight++
	balance := lHeight - rHeight
	if balance == -1 || balance == 0 || balance == 1 {
		updateHeight(n, false)
		return
	}
	// right left imbalance: right rotate right child, left rotate
	if balance < 0 && height(n.right.left) > height(n.right.right) {
		rightRot(n.right)
		leftRot(n)
		updateHeight(n, true)
		return
	}
	// right right imbalance: left rotate
	if balance < 0 {
		leftRot(n)
		updateHeight(n, true)
		return
	}
	// left right imbalance: left rotate left child, right rotate
	if height(n.left.right) > height(n.left.left) {
		leftRot(n.left)
		rightRot(n)
		updateHeight(n, true)
		return
	}
	// left left imbalance: right rotate
	rightRot(n)
	updateHeight(n, true)
}

func (a *AVLTree) Put(key, value []byte) {
	var s stack[*node]
	n := nodeGet()
	n.key = key
	n.value = value
	if a.root == nil {
		a.root = n
		return
	}
	tmp := a.root
	for {
		cmp := bytes.Compare(key, tmp.key)
		if cmp == 0 {
			nodePut(n)
			tmp.value = value
			return
		}
		s.push(tmp)
		if cmp < 0 && tmp.left != nil {
			tmp = tmp.left
			continue
		}
		if cmp < 0 {
			tmp.left = n
			break
		}
		if tmp.right != nil {
			tmp = tmp.right
			continue
		}
		tmp.right = n
		break
	}
	if n == a.root {
		return
	}
	for {
		n, ok := s.pop()
		if !ok {
			break
		}
		updateHeightAndRotateIfNeeded(n)
	}
}

func find(r *node, key []byte) *node {
	if r == nil {
		return nil
	}
	for {
		c := bytes.Compare(key, r.key)
		if c == 0 {
			return r
		}
		if c < 0 && r.left != nil {
			r = r.left
			continue
		}
		if c < 0 {
			return nil
		}
		if r.right != nil {
			r = r.right
			continue
		}
		return nil
	}
}

func findPath(r *node, key []byte) stack[*node] {
	var path stack[*node]
	if r == nil {
		return path
	}

	for {
		c := bytes.Compare(key, r.key)
		if c == 0 {
			return path
		}
		if c < 0 && r.left != nil {
			path.push(r)
			r = r.left
			continue
		}
		if c < 0 {
			return path
		}
		if r.right != nil {
			path.push(r)
			r = r.right
			continue
		}
		return path
	}
}

func (a *AVLTree) Get(key []byte) ([]byte, bool) {
	n := find(a.root, key)
	if n == nil {
		return nil, false
	}
	return n.value, true
}

func parent(r, n *node) *node {
	var p *node
	for {
		c := bytes.Compare(n.key, r.key)
		if c == 0 {
			return p
		}
		if c < 0 && r.left != nil {
			p = r
			r = r.left
			continue
		}
		if c < 0 {
			return nil
		}
		if r.right != nil {
			p = r
			r = r.right
			continue
		}
		return nil
	}
}

func firstp(p, n *node) (p2, n2 *node) {
	p2 = p
	n2 = n
	for {
		if n2.left == nil {
			return p2, n2
		}
		p2 = n2
		n2 = n2.left
	}
} 

func lastp(p, n *node) (p2, n2 *node) {
	p2 = p
	n2 = n
	for {
		if n2.right == nil {
			return p2, n2
		}
		p2 = n2
		n2 = n2.right
	}
}

func (a *AVLTree) Delete(key []byte) {
	r := a.root
	if r == nil {
		return
	}
	n := find(r, key)
	if n == nil {
		return
	}
	p := parent(r, n)
	var n2 *node
	for !(n.left == nil && n.right == nil) {
		if n.left != nil {
			p, n2 = lastp(n, n.left)
			n.key = n2.key
			n.value = n2.value
			n = n2
			continue
		}
		p, n2 = firstp(n, n.right)
		n.key = n2.key
		n.value = n2.value
		n = n2
	}

	if p == nil {
		nodePut(n)
		a.root = nil
		return
	} else if p.left == n {
		p.left = nil
		nodePut(n)
	} else {
		p.right = nil
		nodePut(n)
	}

	path := findPath(r, p.key)
	ok := true
	for ok {
		updateHeightAndRotateIfNeeded(p)
		p, ok = path.pop()
	}

	a.root = r
}

func forEach(r *node, f func(n *node)) {
	var ok bool
	var s stack[*node]
	if r == nil {
		return
	}
	for {
		for r != nil {
			s.push(r)
			r = r.left
		}
		r, ok = s.pop()
		if !ok {
			break
		}
		f(r)
		r = r.right
	}
}

func (a *AVLTree) ForEach(f func(key, value []byte)) {
	r := a.root
	forEach(r, func(n *node) {
		f(n.key, n.value)
	})
}

var resetNodePool = sync.Pool{
	New: func() any {
		return []*node{}
	},
}

func (a *AVLTree) Reset() {
	var nodes = resetNodePool.Get().([]*node)
	forEach(a.root, func(n *node) {
		nodes = append(nodes, n)
	})
	a.root = nil
	for i := range nodes {
		nodePut(nodes[i])
	}
	resetNodePool.Put(nodes[:0])
}
