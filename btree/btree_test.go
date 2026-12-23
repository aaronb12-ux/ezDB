package btree_test

import (
	"aaron/ezDB/btree"
	"aaron/ezDB/filemanager"
	"aaron/ezDB/testing-utils"
	"fmt"
	"path/filepath"
	"testing"
	"math/rand"
    "bytes"
)


func newDeleteTestTree(t *testing.T, order int) *btree.BTree {
    t.Helper()

    path := filepath.Join(t.TempDir(), "test.db")
    fm := filemanager.NewFileMgr(4096, path)

    tree, err := btree.MakeTree(order, fm)
    if err != nil {
        t.Fatal(err)
    }

    t.Cleanup(func() {
        if f := tree.FileMgr.GetOpenedFile(); f != nil {
            _ = f.Close()
        }
    })

    return tree
}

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

	// setup
	filmgr := filemanager.NewFileMgr(4096, "testbtree.db")
	tree, _ := btree.MakeTree(4, filmgr)

	// insert first
	e0 := tree.Insert(0, []byte("val0"))
	if e0 != nil {
		t.Logf("error inserting value 0 %v", e0)
	} else {
		t.Log("added value 0")
	}

	// insert second
	e1 := tree.Insert(1, []byte("val1"))
	if e1 != nil {
		t.Logf("error inserting value 1 %v", 1)
	} else {
		t.Log("added value 1")
	}

	// insert third
	e2 := tree.Insert(2, []byte("val2"))
	if e2 != nil {
		t.Logf("error inserting value 2 %v", 2)
	} else {
		t.Log("added value 2")
	}

	// checking new stats
	t.Logf("Here are the stats of the tree: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	e3 := tree.Insert(3, []byte("val3"))
	if e3 != nil {
		t.Logf("error inserting value 3 %v", e3)
	} else {
		t.Log("added value 3")
	}

	// checking new stats - everything looks good
	t.Logf("Here are the stats of the tree after split: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	// testing reading in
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
	// setup
	filmgr := filemanager.NewFileMgr(4096, "testbtree.db")
	tree, _ := btree.MakeTree(4, filmgr)

	// insert first
	e0 := tree.Insert(0, []byte("val0"))
	if e0 != nil {
		t.Logf("error inserting value 0 %v", e0)
	} else {
		t.Log("added value 0")
	}

	// insert second
	e1 := tree.Insert(1, []byte("val1"))
	if e1 != nil {
		t.Logf("error inserting value 1 %v", 1)
	} else {
		t.Log("added value 1")
	}

	// insert third
	e2 := tree.Insert(2, []byte("val2"))
	if e2 != nil {
		t.Logf("error inserting value 2 %v", 2)
	} else {
		t.Log("added value 2")
	}

	// checking new stats
	t.Logf("Here are the stats of the tree: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	e3 := tree.Insert(3, []byte("val3"))
	if e3 != nil {
		t.Logf("error inserting value 3 %v", e3)
	} else {
		t.Log("added value 3")
	}

	//mchecking new stats - everything looks good
	t.Logf("Here are the stats of the tree after split: height - %v, nextblock - %v, size - %v, order - %v", tree.Height, tree.NextBlock, tree.Size, tree.Order)

	// testing reading in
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

	for i := 0; i < 20; i++ {
		err := tree.Insert(i, []byte(fmt.Sprintf("val%d", i)))
		if err != nil {
			t.Fatalf("failed to insert key %d: %v", i, err)
		}
	}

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

func TestPersistenceAfterReopen(t *testing.T) {
    path := filepath.Join(t.TempDir(), "test.db")

    // Create database
    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    // Insert 20 records
    for i := 0; i < 20; i++ {
        value := []byte(fmt.Sprintf("val%d", i))

        if err := db.Put(i, value); err != nil {
            t.Fatalf("failed to insert key %d: %v", i, err)
        }
    }

    // Close database and persist metadata
    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }

    // Reopen database from the same file
    db, err = testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to reopen database: %v", err)
    }
    defer db.Close()

    // Verify metadata
    stats := db.Stats()

    if stats.Size != 20 {
        t.Fatalf("expected size 20, got %d", stats.Size)
    }

    if stats.Height != 3 {
        t.Fatalf("expected height 3, got %d", stats.Height)
    }

    // Verify every record survived reopening
    for i := 0; i < 20; i++ {
        value, found := db.Get(i)

        if !found {
            t.Fatalf("key %d not found after reopening", i)
        }

        expected := fmt.Sprintf("val%d", i)
        if string(value) != expected {
            t.Fatalf("key %d: expected %q, got %q", i, expected, value)
        }
    }
}


func TestPersistenceAfterReopenAndInsert(t *testing.T) {
    path := filepath.Join(t.TempDir(), "test.db")

    // Create database and insert initial records
    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    for i := 0; i < 20; i++ {
        value := []byte(fmt.Sprintf("val%d", i))
        if err := db.Put(i, value); err != nil {
            t.Fatalf("failed to insert key %d: %v", i, err)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }

    // Reopen existing database
    db, err = testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to reopen database: %v", err)
    }

    // Insert 20 additional records
    for i := 20; i < 40; i++ {
        value := []byte(fmt.Sprintf("val%d", i))
        if err := db.Put(i, value); err != nil {
            t.Fatalf("failed to insert key %d after reopening: %v", i, err)
        }
    }

    if db.Size() != 40 {
        t.Fatalf("expected size 40, got %d", db.Size())
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database after additional inserts: %v", err)
    }

    // Reopen a second time
    db, err = testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to reopen database a second time: %v", err)
    }
    defer db.Close()

    // Verify all 40 records
    if db.Size() != 40 {
        t.Fatalf("expected size 40 after second reopen, got %d", db.Size())
    }

    for i := 0; i < 40; i++ {
        value, found := db.Get(i)

        if !found {
            t.Fatalf("key %d not found after second reopen", i)
        }

        expected := fmt.Sprintf("val%d", i)
        if string(value) != expected {
            t.Fatalf("key %d: expected %q, got %q", i, expected, value)
        }
    }
}


func TestRandomizedInsertion(t *testing.T) {
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }
    defer db.Close()

    // Generate 100 keys
    keys := rand.New(rand.NewSource(42)).Perm(100)

    // Insert in randomized order
    for _, key := range keys {
        value := []byte(fmt.Sprintf("val%d", key))

        if err := db.Put(key, value); err != nil {
            t.Fatalf("failed to insert key %d: %v", key, err)
        }
    }

    // Verify database size
    if db.Size() != 100 {
        t.Fatalf("expected size 100, got %d", db.Size())
    }

    // Verify every key and value
    for i := 0; i < 100; i++ {
        value, found := db.Get(i)

        if !found {
            t.Fatalf("key %d not found", i)
        }

        expected := fmt.Sprintf("val%d", i)
        if string(value) != expected {
            t.Fatalf("key %d: expected %q, got %q", i, expected, value)
        }
    }
}


func TestDescendingInsertion(t *testing.T) { // Tests whether the tree handles the opposite of the original ascending insertion pattern
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    for i := 100; i >= 1; i-- {
        value := []byte(fmt.Sprintf("val%d", i))

        if err := db.Put(i, value); err != nil {
            t.Fatalf("failed to insert key %d: %v", i, err)
        }
    }

    if db.Size() != 100 {
        t.Fatalf("expected size 100, got %d", db.Size())
    }

    for i := 1; i <= 100; i++ {
        value, found := db.Get(i)

        if !found {
            t.Fatalf("key %d not found", i)
        }

        expected := fmt.Sprintf("val%d", i)
        if string(value) != expected {
            t.Fatalf("key %d: expected %q, got %q", i, expected, value)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }
}


func TestDuplicateKeyUpdate(t *testing.T) { // Tests that inserting an existing key updates its value without increasing the database size
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    for i := 0; i < 10; i++ {
        if err := db.Put(i, []byte(fmt.Sprintf("val%d", i))); err != nil {
            t.Fatalf("failed to insert key %d: %v", i, err)
        }
    }

    originalSize := db.Size()

    // Update an existing key
    if err := db.Put(5, []byte("updated")); err != nil {
        t.Fatalf("failed to update key 5: %v", err)
    }

    if db.Size() != originalSize {
        t.Fatalf("size changed after duplicate update: expected %d, got %d",
            originalSize, db.Size())
    }

    value, found := db.Get(5)

    if !found {
        t.Fatal("key 5 not found after update")
    }

    if string(value) != "updated" {
        t.Fatalf("expected updated value, got %q", value)
    }

    // Verify other keys were unaffected
    for i := 0; i < 10; i++ {
        if i == 5 {
            continue
        }

        value, found := db.Get(i)
        if !found {
            t.Fatalf("key %d disappeared after update", i)
        }

        expected := fmt.Sprintf("val%d", i)
        if string(value) != expected {
            t.Fatalf("key %d: expected %q, got %q", i, expected, value)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }
}
 
func TestEmptyDatabase(t *testing.T) { // Tests that Get() behaves correctly when no records have been inserted
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    if db.Size() != 0 {
        t.Fatalf("expected size 0, got %d", db.Size())
    }

    value, found := db.Get(10)

    if found {
        t.Fatalf("expected key not to exist, got value %q", value)
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }
}


func TestMissingKey(t *testing.T) { // Tests that searching for a nonexistent key in a populated tree doesn't return an incorrect result.
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    for i := 0; i < 20; i++ {
        if err := db.Put(i, []byte(fmt.Sprintf("val%d", i))); err != nil {
            t.Fatalf("failed to insert key %d: %v", i, err)
        }
    }

    missingKeys := []int{-10, -1, 20, 50, 100}

    for _, key := range missingKeys {
        value, found := db.Get(key)

        if found {
            t.Fatalf("unexpectedly found missing key %d with value %q", key, value)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }
}



func TestRandomizedInsertionPersistence(t *testing.T) { // This adds disk persistence to the scenario of random puts and gets.
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    keys := rand.New(rand.NewSource(42)).Perm(100)

    for _, key := range keys {
        if err := db.Put(key, []byte(fmt.Sprintf("val%d", key))); err != nil {
            t.Fatalf("failed to insert key %d: %v", key, err)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }

    // Reopen
    db, err = testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to reopen database: %v", err)
    }

    if db.Size() != 100 {
        t.Fatalf("expected size 100, got %d", db.Size())
    }

    for i := 0; i < 100; i++ {
        value, found := db.Get(i)

        if !found {
            t.Fatalf("key %d not found after reopening", i)
        }

        expected := fmt.Sprintf("val%d", i)
        if string(value) != expected {
            t.Fatalf("key %d: expected %q, got %q", i, expected, value)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }
}


func TestUpdatePersistence(t *testing.T) { // This ensures duplicate-key updates survive reopening
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    for i := 0; i < 20; i++ {
        if err := db.Put(i, []byte(fmt.Sprintf("val%d", i))); err != nil {
            t.Fatalf("failed to insert key %d: %v", i, err)
        }
    }

    if err := db.Put(10, []byte("updated")); err != nil {
        t.Fatalf("failed to update key 10: %v", err)
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }

    db, err = testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to reopen database: %v", err)
    }

    value, found := db.Get(10)

    if !found {
        t.Fatal("key 10 not found after reopening")
    }

    if string(value) != "updated" {
        t.Fatalf("expected updated value, got %q", value)
    }

    if db.Size() != 20 {
        t.Fatalf("expected size 20, got %d", db.Size())
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }
}
 
func TestDifferentValueLengths(t *testing.T) { // leaf serialization stores variable-length values
    path := filepath.Join(t.TempDir(), "test.db")

    db, err := testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to create database: %v", err)
    }

    values := map[int][]byte{
        1: []byte("a"),
        2: []byte("short"),
        3: []byte("a much longer value"),
        4: []byte(""),
        5: []byte("another value with a different length"),
    }

    for key, value := range values {
        if err := db.Put(key, value); err != nil {
            t.Fatalf("failed to insert key %d: %v", key, err)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }

    db, err = testingutils.Open(path, 4096, 4)
    if err != nil {
        t.Fatalf("failed to reopen database: %v", err)
    }

    for key, expected := range values {
        actual, found := db.Get(key)

        if !found {
            t.Fatalf("key %d not found after reopening", key)
        }

        if string(actual) != string(expected) {
            t.Fatalf("key %d: expected %q, got %q", key, expected, actual)
        }
    }

    if err := db.Close(); err != nil {
        t.Fatalf("failed to close database: %v", err)
    }
}

func TestSimpleDeletion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := testingutils.Open(path, 4096, 4)
	if err != nil {
		t.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Insert several keys.
	for i := 0; i < 5; i++ {
		db.Put(i, []byte(fmt.Sprintf("val%d", i)))
	}

	// Verify the target key exists before deletion.
	value, found := db.Get(2)
	if !found {
		t.Fatal("Expected key 2 to exist before deletion")
	}
	if string(value) != "val2" {
		t.Fatalf("Expected val2, got %s", string(value))
	}

	// Delete key 2.
	deleted, err := db.Delete(2)
	if err != nil {
		t.Fatalf("Unexpected error deleting key 2: %v", err)
	}
	if !deleted {
		t.Fatal("Expected deletion of key 2 to succeed")
	}

	// Verify key 2 is no longer accessible.
	value, found = db.Get(2)
	if found {
		t.Fatalf("Expected key 2 to be deleted, but got value %s", string(value))
	}

	// Verify other keys remain accessible.
	for i := 0; i < 5; i++ {
		if i == 2 {
			continue
		}

		value, found := db.Get(i)
		if !found {
			t.Fatalf("Expected key %d to still exist", i)
		}
		if string(value) != fmt.Sprintf("val%d", i) {
			t.Fatalf("Key %d: expected val%d, got %s",
				i, i, string(value))
		}
	}

	// Verify deleting the same key twice returns the expected result.
	deleted, err = db.Delete(2)
	if err == nil {
		t.Fatal("Expected an error when deleting an already deleted key")
	}
	if deleted {
		t.Fatal("Expected second deletion to return false")
	}
}

func TestDeleteEmptyTree(t *testing.T) {
    tree := newDeleteTestTree(t, 4)

    deleted, err := tree.Delete(10)

    if err != nil {
        t.Fatal(err)
    }

    if deleted {
        t.Fatal("expected deletion to return false")
    }
}


func TestDeleteExistingKey(t *testing.T) {
    tree := newDeleteTestTree(t, 4)

    if err := tree.Insert(10, []byte("hello")); err != nil {
        t.Fatal(err)
    }

    deleted, err := tree.Delete(10)

    if err != nil {
        t.Fatal(err)
    }

    if !deleted {
        t.Fatal("expected deletion to return true")
    }

    value, found, err := tree.Get(10)

    if err != nil {
        t.Fatal(err)
    }

    if found {
        t.Fatalf("deleted key should not be found, got %s", value)
    }
}


func TestDeleteNonexistentKey(t *testing.T) {
    tree := newDeleteTestTree(t, 4)

    if err := tree.Insert(10, []byte("hello")); err != nil {
        t.Fatal(err)
    }

    deleted, err := tree.Delete(99)

    if err != nil {
        t.Fatal(err)
    }

    if deleted {
        t.Fatal("expected deletion to return false")
    }

    value, found, err := tree.Get(10)

    if err != nil {
        t.Fatal(err)
    }

    if !found || !bytes.Equal(value, []byte("hello")) {
        t.Fatal("existing key was unexpectedly affected")
    }
}


func TestDeleteAlreadyDeletedKey(t *testing.T) {
    tree := newDeleteTestTree(t, 4)

    if err := tree.Insert(10, []byte("hello")); err != nil {
        t.Fatal(err)
    }

    _, err := tree.Delete(10)
    if err != nil {
        t.Fatal(err)
    }

    deleted, err := tree.Delete(10)

    if err == nil {
        t.Fatal("expected error when deleting an already deleted key")
    }

    if deleted {
        t.Fatal("expected deletion to return false")
    }
}


func TestDeleteDoesNotAffectOtherKeys(t *testing.T) {
    tree := newDeleteTestTree(t, 4)

    for i := 0; i < 10; i++ {
        value := []byte(fmt.Sprintf("value%d", i))

        if err := tree.Insert(i, value); err != nil {
            t.Fatal(err)
        }
    }

    _, err := tree.Delete(5)
    if err != nil {
        t.Fatal(err)
    }

    for i := 0; i < 10; i++ {
        value, found, err := tree.Get(i)

        if err != nil {
            t.Fatal(err)
        }

        if i == 5 {
            if found {
                t.Fatalf("key %d should be deleted", i)
            }
            continue
        }

        expected := []byte(fmt.Sprintf("value%d", i))

        if !found || !bytes.Equal(value, expected) {
            t.Fatalf("key %d was unexpectedly affected", i)
        }
    }
}


func TestDeleteAcrossMultipleLeaves(t *testing.T) {
    tree := newDeleteTestTree(t, 4)

    for i := 0; i < 30; i++ {
        if err := tree.Insert(i, []byte(fmt.Sprintf("value%d", i))); err != nil {
            t.Fatal(err)
        }
    }

    keysToDelete := []int{0, 3, 8, 14, 19, 25, 29}

    for _, key := range keysToDelete {
        deleted, err := tree.Delete(key)

        if err != nil {
            t.Fatalf("error deleting key %d: %v", key, err)
        }

        if !deleted {
            t.Fatalf("expected key %d to be deleted", key)
        }
    }

    for i := 0; i < 30; i++ {
        _, found, err := tree.Get(i)

        if err != nil {
            t.Fatal(err)
        }

        shouldExist := true

        for _, deletedKey := range keysToDelete {
            if i == deletedKey {
                shouldExist = false
                break
            }
        }

        if found != shouldExist {
            t.Fatalf("unexpected lookup result for key %d: found=%v", i, found)
        }
    }
}