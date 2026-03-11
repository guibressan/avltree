package avltree

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"testing"
)

func dKeys() [][]byte {
	return [][]byte{
		{0},{1},{2},{5},{8},{12},{13},{14},{11},{4},{9},{10},{3},{6},
		{7},
	}
}

func TestPut(t *testing.T) {
	v := []byte{}
	keys := dKeys()
	tree := &AVLTree{}
	expected := []debugNode {
		{[]byte{0}, 0, []byte{1}, 2},
		{[]byte{1}, 2, []byte{5}, 4},
		{[]byte{2}, 0, []byte{3}, 1},
		{[]byte{3}, 1, []byte{1}, 2},
		{[]byte{4}, 0, []byte{3}, 1},
		{[]byte{5}, 4, []byte{}, 0},
		{[]byte{6}, 0, []byte{7}, 1},
		{[]byte{7}, 1, []byte{9}, 2},
		{[]byte{8}, 0, []byte{7}, 1},
		{[]byte{9}, 2, []byte{12}, 3},
		{[]byte{10}, 0, []byte{11}, 1},
		{[]byte{11}, 1, []byte{9}, 2},
		{[]byte{12}, 3, []byte{5}, 4},
		{[]byte{13}, 1, []byte{12}, 3},
		{[]byte{14}, 0, []byte{13}, 1},
	}
	for _, k := range keys {
		tree.Put(k, v)
	}
	debugTreeCMP(t, expected, tree.debugNodes())
}

func TestPutLL(t *testing.T) {
	v := []byte{}
	keys := [][]byte{{3},{2},{1}}
	tree := &AVLTree{}
	expected := []debugNode {
		{[]byte{1}, 0, []byte{2}, 1},
		{[]byte{2}, 1, []byte{}, 0},
		{[]byte{3}, 0, []byte{2}, 1},
	}
	for _, k := range keys {
		tree.Put(k, v)
	}
	debugTreeCMP(t, expected, tree.debugNodes())
}

func TestPutLR(t *testing.T) {
	v := []byte{}
	keys := [][]byte{{3},{1},{2}}
	tree := &AVLTree{}
	expected := []debugNode {
		{[]byte{1}, 0, []byte{2}, 1},
		{[]byte{2}, 1, []byte{}, 0},
		{[]byte{3}, 0, []byte{2}, 1},
	}
	for _, k := range keys {
		tree.Put(k, v)
	}
	debugTreeCMP(t, expected, tree.debugNodes())
}

func TestPutRL(t *testing.T) {
	v := []byte{}
	keys := [][]byte{{1},{3},{2}}
	tree := &AVLTree{}
	expected := []debugNode {
		{[]byte{1}, 0, []byte{2}, 1},
		{[]byte{2}, 1, []byte{}, 0},
		{[]byte{3}, 0, []byte{2}, 1},
	}
	for _, k := range keys {
		tree.Put(k, v)
	}
	debugTreeCMP(t, expected, tree.debugNodes())
}

func TestPutRR(t *testing.T) {
	v := []byte{}
	keys := [][]byte{{1},{2},{3}}
	tree := &AVLTree{}
	expected := []debugNode {
		{[]byte{1}, 0, []byte{2}, 1},
		{[]byte{2}, 1, []byte{}, 0},
		{[]byte{3}, 0, []byte{2}, 1},
	}
	for _, k := range keys {
		tree.Put(k, v)
	}
	debugTreeCMP(t, expected, tree.debugNodes())
}

func TestGet(t *testing.T) {
	keys := dKeys()
	tree := &AVLTree{}
	tests := []struct {
		key []byte
		ok bool
	}{
		{[]byte{0}, true},
		{[]byte{1}, true},
		{[]byte{2}, true},
		{[]byte{3}, true},
		{[]byte{4}, true},
		{[]byte{5}, true},
		{[]byte{6}, true},
		{[]byte{7}, true},
		{[]byte{8}, true},
		{[]byte{9}, true},
		{[]byte{10}, true},
		{[]byte{11}, true},
		{[]byte{12}, true},
		{[]byte{13}, true},
		{[]byte{14}, true},
		{[]byte{15}, false},
	}
	for _, k := range keys {
		tree.Put(k, k)
	}
	for _, test := range tests {
		v, ok := tree.Get(test.key)
		if ok != test.ok {
			t.Fatalf("test: %+v, expected %t, got %t", test,
				test.ok, ok)
		}
		if !ok {
			continue
		}
		if !bytes.Equal(v, test.key) {
			t.Fatalf("test: %+v, value, expected %d, got %d", test,
				test.key, v)
		}
	}
}

func TestDelete(t *testing.T) {
	keys := dKeys()
	keys2Del := [][]byte{
		{0},{1},{2},{3},{4},{5},{6},{7},{8},{9},{10},{11},{12},{13},
		{14},
	}
	tree := &AVLTree{}
	tests := []struct {
		key []byte
		ok bool
	}{}
	for _, k := range keys {
		tree.Put(k, k)
	}
	for _, k := range keys2Del {
		tree.Delete(k)
	}
	dk := tree.debugNodes()
	if len(dk) != 0 {
		t.Fatalf("expected empty, got %+v", dk)
	}
	for _, test := range tests {
		v, ok := tree.Get(test.key)
		if ok != test.ok {
			t.Fatalf("test: %+v, expected %t, got %t", test,
				test.ok, ok)
		}
		if !bytes.Equal(v, test.key) {
			t.Fatalf("test: %+v, value, expected %d, got %d", test,
				test.key, v)
		}
	}
}

func TestDelete2(t *testing.T) {
	keys := dKeys()
	keys2Del := [][]byte{
		{0},{1},{2},{3},{4},{5},{6},{7},{9},{10},{11},{12},{13},
		{14},
	}
	tree := &AVLTree{}
	tests := []struct {
		key []byte
		ok bool
	}{
		{[]byte{0}, false},
		{[]byte{1}, false},
		{[]byte{2}, false},
		{[]byte{3}, false},
		{[]byte{4}, false},
		{[]byte{5}, false},
		{[]byte{6}, false},
		{[]byte{7}, false},
		{[]byte{8}, true},
		{[]byte{9}, false},
		{[]byte{10}, false},
		{[]byte{11}, false},
		{[]byte{12}, false},
		{[]byte{13}, false},
		{[]byte{14}, false},
		{[]byte{15}, false},
	}
	for _, k := range keys {
		tree.Put(k, k)
	}
	for _, k := range keys2Del {
		tree.Delete(k)
	}
	for _, test := range tests {
		v, ok := tree.Get(test.key)
		if ok != test.ok {
			t.Fatalf("test: %+v, expected %t, got %t", test,
				test.ok, ok)
		}
		if !ok {
			continue
		}
		if !bytes.Equal(v, test.key) {
			t.Fatalf("test: %+v, value, expected %d, got %d", test,
				test.key, v)
		}
	}
}

func TestDelete3(t *testing.T) {
	keys := dKeys()
	keys2Del := [][]byte{{5},{0}}
	tree := &AVLTree{}
	expected := []debugNode{
		{[]byte{1}, 0, []byte{2}, 1},
		{[]byte{2}, 1, []byte{4}, 2},
		{[]byte{3}, 0, []byte{2}, 1},
		{[]byte{4}, 2, []byte{9}, 3},
		{[]byte{6}, 0, []byte{7}, 1},
		{[]byte{7}, 1, []byte{4}, 2},
		{[]byte{8}, 0, []byte{7}, 1},
		{[]byte{9}, 3, []byte{}, 0},
		{[]byte{10}, 0, []byte{11}, 1},
		{[]byte{11}, 1, []byte{12}, 2},
		{[]byte{12}, 2, []byte{9}, 3},
		{[]byte{13}, 1, []byte{12}, 2},
		{[]byte{14}, 0, []byte{13}, 1},
	}
	for _, k := range keys {
		tree.Put(k, k)
	}
	for _, k := range keys2Del {
		tree.Delete(k)
	}
	debugTreeCMP(t, expected, tree.debugNodes())
}

func TestForEach(t *testing.T) {
	keys := dKeys()
	exp := dKeys()
	slices.SortFunc(exp, func(a, b []byte) int {
		return bytes.Compare(a, b)
	})
	tree := &AVLTree{}
	for _, k := range keys {
		tree.Put(k, k)
	}
	curr := [][]byte{}
	tree.ForEach(func(key, value []byte) {
		curr = append(curr, key)
	})
	min := min(len(exp), len(curr))
	for i := range min {
		ok := bytes.Equal(exp[i], curr[i])
		if !ok {
			t.Fatalf("exp %d, got %d", exp[i], curr[i])
		}
	}
	if len(exp) != len(curr) {
		t.Fatalf("bad len: exp %d, got %d", len(exp), len(curr))
	}
}

func TestReset(t *testing.T) {
	keys := dKeys()
	tree := &AVLTree{}
	expected := []debugNode{}
	for _, k := range keys {
		tree.Put(k, k)
	}
	tree.Reset()
	debugTreeCMP(t, expected, tree.debugNodes())
	if len(nodePool.items) != len(keys) {
		t.Fatalf("not all nodes being returned to the pool")
	}
}

func BenchmarkTree(b *testing.B) {
	const count = 1_000_000
	nums := make([]int64, 0, count)
	keys := make([][8]byte, count)
	var start = (int64(count)/2)*-1
	for range count {
		nums = append(nums, start)
		start++
	}
	s := rand.NewSource(0x1234567887654321)
	for i := range count {
		idx := int(s.Int63()) % len(nums)
		keyInt := nums[idx]
		nums = rm(nums, idx)
		binary.LittleEndian.PutUint64(keys[i][:], uint64(keyInt))
	}
	nums = nil
	tree := &AVLTree{}
	{
		for i := range keys {
			tree.Put(keys[i][:], keys[i][:])
		}
		tree.Reset()
	}
	for b.Loop() {
		for i := range keys {
			tree.Put(keys[i][:], keys[i][:])
		}
		for i := range keys {
			tree.Delete(keys[i][:])
		}
	}
}

func debugTreeCMP(t *testing.T, exp, curr []debugNode)  {
	min := min(len(exp), len(curr))
	for i := range min {
		e, c := &exp[i], &curr[i]
		ok := bytes.Equal(e.key, c.key)
		if !ok {
			t.Fatalf("key: exp %+v, curr %+v", e.key, c.key)
		}
		ok = e.height == c.height
		if !ok {
			t.Fatalf("height: exp %d, curr %d", e.height, c.height)
		}
		ok = bytes.Equal(e.parentKey, c.parentKey)
		if !ok {
			t.Fatalf("pKey: exp %+v, curr %+v", e.parentKey,
				c.parentKey)
		}
		ok = e.parentHeight == c.parentHeight 
		if !ok {
			t.Fatalf("pHeight: exp %d, curr %d", e.parentHeight,
				c.parentHeight)
		}
	}
	if len(exp) != len(curr) {
		t.Fatalf("length: exp %d, curr %d", len(exp), len(curr))
	}
}

func rm[T any](b []T, i int) []T {
	b[i] = b[len(b)-1]
	b = b[:len(b)-1]
	return b
} 

type debugNode struct {
	key []byte
	height int
	parentKey []byte
	parentHeight int
}

func (a *AVLTree) debugNodes() []debugNode {
	var r []debugNode
	forEach(a.root, func(n *node) {
		var d debugNode
		d.key = n.key
		d.height = n.height
		p := parent(a.root, n)
		if p != nil {
			d.parentKey = p.key
			d.parentHeight = p.height
		}
		r = append(r, d)
	})
	return r
}

func debugTreePrint(nodes []debugNode) string {
	var b strings.Builder
	for i := range nodes {
		fmt.Fprintf(&b, "key %d height %d pkey %d pheight %d\n",
			nodes[i].key, nodes[i].height, nodes[i].parentKey,
			nodes[i].parentHeight)
		
	}
	return b.String()
}

func debugTreePrint2(nodes []debugNode) string {
	var b strings.Builder
	var b2 strings.Builder
	var b3 strings.Builder
	for i := range nodes {
		b2.Reset()
		b3.Reset()
		for j, v := range nodes[i].key {
			fmt.Fprintf(&b2, "%d", v)
			if j != len(nodes[i].key)-1 {
				fmt.Fprintf(&b2, ",")
			}

		}
		for j, v := range nodes[i].parentKey {
			fmt.Fprintf(&b3, "%d", v)
			if j != len(nodes[i].parentKey)-1 {
				fmt.Fprintf(&b3, ",")
			}
		}
		fmt.Fprintf(&b, "{[]byte{%s}, %d, []byte{%s}, %d},\n",
			b2.String(), nodes[i].height, b3.String(),
			nodes[i].parentHeight)
		
	}
	return b.String()
}
