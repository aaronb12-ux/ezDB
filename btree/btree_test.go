package btree_test

import (
	"aaron/ezDB/btree"
	"aaron/ezDB/filemanager"
	"aaron/ezDB/testing-utils"
	"fmt"
	"path/filepath"
	"testing"
)

func TestCreateDB(t *testing.T) {

	filmgr := filemanager.NewFileMgr(4096, "testbtree.db")

	tree, _ := btree.MakeTree(4, filmgr)

	if tree.Height == 0 {
		fmt.Println("successfully made tree with height 0")
	} else {
		t.Fatal("failed making tree")
	}

}

func TestRootInsert(t *testing.T) {

	db, err := testingutils.Open("test.db", 4096, 4)

	if err != nil {
		t.Logf("Error creating the database")
	}

	t.Log("Here is the size of the tree at creationg:")

	err1 := db.Put(0, []byte("entry0"))

	if err1 == nil {
		t.Log("Failed inserting the value 0")
	}

	err2 := db.Put(1, []byte("entry1"))

	if err2 == nil {
		t.Log("Failed inserting the value 0")
	}

	err3 := db.Put(2, []byte("entry3"))

	if err3 == nil {
		t.Log("Failed inserting the value 0")
	}

	db.Close()

}

func TestRootSplit(t *testing.T) {

	//setup
	filmgr := filemanager.NewFileMgr(4096, "testbtree.db")
	tree, _ := btree.MakeTree(4, filmgr)

	//insert first
	e0 := tree.Insert(0, []byte("val0"))
	if e0 != nil {
		t.Logf("error inserting value 0 %v", e0)
	} else {
		t.Log("added value 0")
	}

	//insert second
	e1 := tree.Insert(1, []byte("val1"))
	if e1 != nil {
		t.Logf("error inserting value 1 %v", 1)
	} else {
		t.Log("added value 1")
	}

	//insert third
	e2 := tree.Insert(2, []byte("val2"))
	if e2 != nil {
		t.Logf("error inserting value 2 %v", 2)
	} else {
		t.Log("added value 2")
	}

	//checking new stats
	t.Logf("Here are the stats of the tree: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	e3 := tree.Insert(3, []byte("val3"))
	if e3 != nil {
		t.Logf("error inserting value 3 %v", e3)
	} else {
		t.Log("added value 3")
	}

	//checking new stats - everything looks good
	t.Logf("Here are the stats of the tree after split: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	//testing reading in
	val0, found0, err0 := tree.Get(0)
	if found0 && err0 == nil {
		t.Logf("We found value %v", string(val0))
	} else {
		t.Logf("Error finding value for key 0: %v", err0)
	}

	val1, found1, err1 := tree.Get(1)
	if found1 && err1 == nil {
		t.Logf("We found value %v", string(val1))
	} else {
		t.Logf("Error finding value for key 0: %v", err1)
	}

	val2, found2, err2 := tree.Get(2)
	if found2 && err2 == nil {
		t.Logf("We found value %v", string(val2))
	} else {
		t.Logf("Error finding value for key 0: %v", err2)
	}

	val3, found3, err3 := tree.Get(3)
	if found3 && err3 == nil {
		t.Logf("We found value %v", string(val3))
	} else {
		t.Logf("Error finding value for key 0: %v", err3)
	}

}

func TestInternalSplit(t *testing.T) {
	//setup
	filmgr := filemanager.NewFileMgr(4096, "testbtree.db")
	tree, _ := btree.MakeTree(4, filmgr)

	//insert first
	e0 := tree.Insert(0, []byte("val0"))
	if e0 != nil {
		t.Logf("error inserting value 0 %v", e0)
	} else {
		t.Log("added value 0")
	}

	//insert second
	e1 := tree.Insert(1, []byte("val1"))
	if e1 != nil {
		t.Logf("error inserting value 1 %v", 1)
	} else {
		t.Log("added value 1")
	}

	//insert third
	e2 := tree.Insert(2, []byte("val2"))
	if e2 != nil {
		t.Logf("error inserting value 2 %v", 2)
	} else {
		t.Log("added value 2")
	}

	//checking new stats
	t.Logf("Here are the stats of the tree: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	e3 := tree.Insert(3, []byte("val3"))
	if e3 != nil {
		t.Logf("error inserting value 3 %v", e3)
	} else {
		t.Log("added value 3")
	}

	//checking new stats - everything looks good
	t.Logf("Here are the stats of the tree after split: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	//testing reading in
	val0, found0, err0 := tree.Get(0)
	if found0 && err0 == nil {
		t.Logf("We found value %v", string(val0))
	} else {
		t.Logf("Error finding value for key 0: %v", err0)
	}

	val1, found1, err1 := tree.Get(1)
	if found1 && err1 == nil {
		t.Logf("We found value %v", string(val1))
	} else {
		t.Logf("Error finding value for key 0: %v", err1)
	}

	val2, found2, err2 := tree.Get(2)
	if found2 && err2 == nil {
		t.Logf("We found value %v", string(val2))
	} else {
		t.Logf("Error finding value for key 0: %v", err2)
	}

	val3, found3, err3 := tree.Get(3)
	if found3 && err3 == nil {
		t.Logf("We found value %v", string(val3))
	} else {
		t.Logf("Error finding value for key 0: %v", err3)
	}
}

func createTestTree(t *testing.T, order int) *btree.BTree {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.db")

	fm := filemanager.NewFileMgr(4096, path)
	tree, err := btree.MakeTree(order, fm)
	if err != nil {
		t.Fatalf("failed to create tree: %v", err)
	}

	return tree
}

func TestInternalNodeSplit(t *testing.T) {
	tree := createTestTree(t, 4)

	// Insert enough keys to force multiple leaf splits
	// and eventually an internal node split.
	for i := 0; i < 20; i++ {
		err := tree.Insert(i, []byte(fmt.Sprintf("val%d", i)))
		if err != nil {
			t.Fatalf("failed to insert key %d: %v", i, err)
		}
	}

	// Verify every inserted key can be retrieved.
	for i := 0; i < 20; i++ {
		value, found, err := tree.Get(i)

		if err != nil {
			t.Fatalf("error retrieving key %d: %v", i, err)
		}

		if !found {
			t.Fatalf("key %d was not found", i)
		}

		expected := fmt.Sprintf("val%d", i)

		if string(value) != expected {
			t.Fatalf("key %d: expected %s, got %s", i, expected, string(value))
		}

		t.Logf("Successfully retrieved key %d: %s", i, value)
	}

}
