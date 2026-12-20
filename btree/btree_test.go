package btree_test

import (
	"aaron/ezDB/filemanager"
	"aaron/ezDB/btree"
	"testing"
	"fmt"
	"aaron/ezDB/testing-utils"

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

func TestReadInExistingTree(t *testing.T) {
	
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

func TestInsert(t *testing.T) {

	filmgr := filemanager.NewFileMgr(4096, "test.db")
	tree, _ := btree.MakeTree(4, filmgr)

	fmt.Printf("The current state are before anything: order %d, size %d, nextblock %d, rootblocknum %d", tree.Order, tree.Size, tree.NextBlock, tree.RootBlockNum)
	
	tree.Insert(0, []byte("entry0"))

	fmt.Printf("The current state are first entry: order %d, size %d, nextblock %d, rootblocknum %d", tree.Order, tree.Size, tree.NextBlock, tree.RootBlockNum)

	tree.Insert(1, []byte("entry1"))


	fmt.Printf("The current state after second entry: order %d, size %d, nextblock %d, rootblocknum %d", tree.Order, tree.Size, tree.NextBlock, tree.RootBlockNum)

	tree.WriteMetadata()

	filmgr.GetOpenedFile().Close()

	newfilmgr := filemanager.NewFileMgr(4096, "test.db")
	newtree, _ := btree.MakeTree(4, newfilmgr)

	fmt.Printf("The current state are after loading in: order %d, size %d, nextblock %d, rootblocknum %d", newtree.Order, newtree.Size, newtree.NextBlock, newtree.RootBlockNum)

	



	





}


