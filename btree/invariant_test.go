package btree

import (
	"aaron/ezDB/filemanager"
	"fmt"
	"path/filepath"
	"testing"
	"math/rand"
)


func validateTree(t *testing.T, tree *BTree) {
    t.Helper()

    if tree.RootBlockNum == -1 {
        if tree.Size != 0 {
            t.Fatalf("empty tree has size %d", tree.Size)
        }
        return
    }

    visited := make(map[int]bool)
    leafBlocks := []int{}
    allKeys := []int{}

    var leafDepths []int

    var traverse func(blockNum int, expectedParent int, depth int)

    traverse = func(blockNum int, expectedParent int, depth int) {
        t.Helper()

        if visited[blockNum] {
            t.Fatalf("block %d visited more than once: cycle or duplicate child pointer", blockNum)
        }
        visited[blockNum] = true

        node, err := tree.readNode(blockNum)
        if err != nil {
            t.Fatalf("failed to read node %d: %v", blockNum, err)
        }

        if node.ParentBlock != expectedParent {
            t.Fatalf(
                "node %d: expected parent %d, got %d",
                blockNum, expectedParent, node.ParentBlock,
            )
        }

        if node.NumKeys < 0 || node.NumKeys > tree.Order-1 {
            t.Fatalf(
                "node %d: invalid NumKeys %d",
                blockNum, node.NumKeys,
            )
        }

        if len(node.Keys) < node.NumKeys {
            t.Fatalf("node %d: key slice too small", blockNum)
        }

        // Check sorted keys
        for i := 1; i < node.NumKeys; i++ {
            if node.Keys[i-1] >= node.Keys[i] {
                t.Fatalf(
                    "node %d: keys are not strictly sorted: %v",
                    blockNum, node.Keys[:node.NumKeys],
                )
            }
        }

        if node.IsLeaf {
            leafBlocks = append(leafBlocks, blockNum)
            leafDepths = append(leafDepths, depth)

            if len(node.Values) < node.NumKeys {
                t.Fatalf("leaf %d: value slice too small", blockNum)
            }

            for i := 0; i < node.NumKeys; i++ {
                allKeys = append(allKeys, node.Keys[i])
            }

            return
        }

        // Internal node must have NumKeys + 1 children
        if len(node.ChildBlocks) < node.NumKeys+1 {
            t.Fatalf(
                "internal node %d: expected at least %d children, got %d",
                blockNum, node.NumKeys+1, len(node.ChildBlocks),
            )
        }

        for i := 0; i <= node.NumKeys; i++ {
            childBlock := node.ChildBlocks[i]

            if childBlock < 1 || childBlock >= tree.NextBlock {
                t.Fatalf(
                    "node %d: invalid child block %d",
                    blockNum, childBlock,
                )
            }

            traverse(childBlock, blockNum, depth+1)
        }
    }

    traverse(tree.RootBlockNum, -1, 1)

    // Check all leaves have the same depth
    for i := 1; i < len(leafDepths); i++ {
        if leafDepths[i] != leafDepths[0] {
            t.Fatalf(
                "leaves have different depths: %v",
                leafDepths,
            )
        }
    }

    // Check all keys are globally sorted
    for i := 1; i < len(allKeys); i++ {
        if allKeys[i-1] >= allKeys[i] {
            t.Fatalf("leaf traversal produced unsorted or duplicate keys: %v", allKeys)
        }
    }

    // Check number of keys matches metadata
    if len(allKeys) != tree.Size {
        t.Fatalf(
            "tree size mismatch: metadata says %d, leaves contain %d",
            tree.Size, len(allKeys),
        )
    }

    // Verify leaf linked list
    for i, blockNum := range leafBlocks {
        leaf, err := tree.readNode(blockNum)
        if err != nil {
            t.Fatalf("failed to reread leaf %d: %v", blockNum, err)
        }

        expectedNext := -1
        if i+1 < len(leafBlocks) {
            expectedNext = leafBlocks[i+1]
        }

        if leaf.NextBlock != expectedNext {
            t.Fatalf(
                "leaf %d: expected NextBlock %d, got %d",
                blockNum, expectedNext, leaf.NextBlock,
            )
        }
    }
}


func TestAscendingInsertionInvariants(t *testing.T) {
    path := filepath.Join(t.TempDir(), "test.db")
	fm := filemanager.NewFileMgr(4096, path)

    tree, err := MakeTree(4, fm)
    if err != nil {
        t.Fatal(err)
    }

    for i := 0; i < 100; i++ {
        if err := tree.Insert(i, []byte(fmt.Sprintf("val%d", i))); err != nil {
            t.Fatalf("insert %d: %v", i, err)
        }
    }

    validateTree(t, tree)
	tree.FileMgr.GetOpenedFile().Close()
}


func TestRandomizedInsertionInvariants(t *testing.T) {
    path := filepath.Join(t.TempDir(), "test.db")

	fm := filemanager.NewFileMgr(4096, path)

	tree, err := MakeTree(4, fm)

    if err != nil {
        t.Fatal(err)
    }

    keys := rand.New(rand.NewSource(42)).Perm(100)

    for _, key := range keys {
        if err := tree.Insert(key, []byte(fmt.Sprintf("val%d", key))); err != nil {
            t.Fatalf("insert %d: %v", key, err)
        }
    }

    validateTree(t, tree)
}



func TestPersistenceInvariants(t *testing.T) { 
    path := filepath.Join(t.TempDir(), "test.db")

    fm := filemanager.NewFileMgr(4096, path)

	tree, err := MakeTree(4, fm)

    if err != nil {
        t.Fatal(err)
    }

    keys := rand.New(rand.NewSource(42)).Perm(100)

    for _, key := range keys {
        if err := tree.Insert(key, []byte(fmt.Sprintf("val%d", key))); err != nil {
            t.Fatalf("insert %d: %v", key, err)
        }
    }

    if err := fm.GetOpenedFile().Close(); err != nil {
        t.Fatal(err)
    }

    new_path := filepath.Join(t.TempDir(), "test.db")

    new_fm := filemanager.NewFileMgr(4096, new_path)

	new_tree, err := MakeTree(4, new_fm)
    
    if err != nil {
        t.Fatal(err)
    }

    validateTree(t, new_tree)
    new_fm.GetOpenedFile().Close()
}

