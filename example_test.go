package avltree_test

import (
	"bytes"
	"testing"

	"github.com/guibressan/avltree"
)

func TestExampleAVLTree(t *testing.T) {
	// Optionally, pre allocate nodes
	avltree.PreAlloc(10_000)

	// Instantiate the tree
	tree := &avltree.AVLTree{}

	// Reduce GC load by returning all nodes to the node pool
	//
	// If you forget to do this, the GC will clean the resources
	defer tree.Reset()

	// Add a new node (or overwrite an existing one)
	key := []byte{0}
	value := []byte{1}
	tree.Put(key, value)

	// Lookup for key given value
	val, found := tree.Get(key)
	if !found {
		t.Fatal("unexpected")
	}
	if !bytes.Equal(val, value) {
		t.Fatal("unexpected")
	}

	// Iterate over values
	tree.ForEach(func(key, value []byte) {
		// do something...

		// OBS: the only safe write operation inside the loop is 
		// changing the value.
	})
	
	// Delete a node, it will be removed from the tree and added to the
	// node pool
	tree.Delete(key)
}
