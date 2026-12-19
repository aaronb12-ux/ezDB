package btree_test

import (
	"aaron/ezDB/filemanager"
	"aaron/ezDB/btree"
	"testing"
	"fmt"
	"aaron/ezDB/database"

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
	
	database.Open()
	t.Logf("Making a new tree")
	filemgr := filemanager.NewFileMgr(4096, "test.db")
	tree, err := btree.MakeTree(4, filemgr)

	if err != nil {
		fmt.Print(err)
	}

	t.Logf("These are the current contents of the tree: Root Block Num %d, Order %d, Size %d, Height %d, NextBlock %d", 
	tree.RootBlockNum, tree.Order, tree.Size, tree.Height, tree.NextBlock)

	err1 := tree.Insert(0, []byte("adding value 0"))

	if err1 == nil {
		t.Log("Inserted value 0")
	}

	
	existing, _ := btree.MakeTree(4, filemgr)

	t.Logf("These are the current contents of the tree: Root Block Num %d, Order %d, Size %d, Height %d, NextBlock %d", 
	existing.RootBlockNum, existing.Order, existing.Size, existing.Height, existing.NextBlock)





	





	


}