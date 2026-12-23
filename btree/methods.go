package btree

import (
	//"fmt"
	"fmt"
	"sort"
)

func (tree *BTree) Get(key int) ([]byte, bool, error) {

	if tree.RootBlockNum == -1 {
		return nil, false, nil
	}

	leafBlockNumber, err := tree.findLeafBlock(key)

	if err != nil {
		return nil, false, err
	}

	leaf, err := tree.readNode(leafBlockNumber)

	if err != nil {
		return nil, false, err
	}

	i := sort.SearchInts(leaf.Keys[:leaf.NumKeys], key)

	if i >= leaf.NumKeys || leaf.Keys[i] != key {
		return nil, false, nil
	}

	if leaf.IsDeleted[i] == 1 {
		return nil, false, nil
	}

	return leaf.Values[i], true, nil
}

// traverses the tree to find the leaf block where a key should be
func (tree *BTree) findLeafBlock(key int) (int, error) {

	blockNum := tree.RootBlockNum

	for {
		node, err := tree.readNode(blockNum) //take data at the block number and read it into a node object
		if err != nil {
			return -1, err
		}

		if node.IsLeaf { //if we have reached a leaf, we are done
			return blockNum, nil
		}

		i := sort.Search(len(node.Keys[:node.NumKeys]), func(i int) bool {
			return key < node.Keys[i]
		})

		blockNum = node.ChildBlocks[i]
	}
}

func (tree *BTree) Insert(key int, value []byte) error {

	if tree.RootBlockNum == -1 { //if tree is empty...

		blockNum := tree.allocateBlock()

		leaf := &Node{ //create first root node
			IsLeaf:      true,
			NumKeys:     1,
			Keys:        make([]int, tree.Order),
			Values:      make([][]byte, tree.Order),
			NextBlock:   -1,
			ParentBlock: -1,
			IsDeleted:   make([]int, tree.Order),
		}

		leaf.Keys[0] = key //fill in values
		leaf.Values[0] = value

		err := tree.writeNode(blockNum, leaf) //write node to disk at block 'blockNum'

		if err != nil {
			return err
		}

		tree.RootBlockNum = blockNum
		tree.Size = 1
		tree.Height = 1
		return nil
	}

	leafBlockNum, err := tree.findLeafBlock(key) //get the block number of the node where the key should be at

	if err != nil {
		return err
	}

	leaf, err := tree.readNode(leafBlockNum) //take the block data from the disk and read it into a page which is then converted to a node

	if err != nil {
		return err
	}

	existed := tree.insertIntoLeaf(leaf, key, value) //insert the key value pair into the leaf

	if existed { //updating the value if it exists already and writing to the disk

		err = tree.writeNode(leafBlockNum, leaf) //write the updated leaf (node) back to the disk
		return err
	}

	tree.Size++

	err = tree.writeNode(leafBlockNum, leaf) //now write the inserted node to the disk

	if err != nil {
		return err
	}

	if leaf.NumKeys > tree.Order-1 { //perform a split if the number of keys in the leaf node is greater than order - 1 (b+ tree rule)
		return tree.splitLeaf(leafBlockNum, leaf)
	}

	return nil
}

func (tree *BTree) insertIntoLeaf(leaf *Node, key int, value []byte) bool {

	i := sort.SearchInts(leaf.Keys[:leaf.NumKeys], key) //finds the index of where we should insert the new key in the existing keys (sorted)

	if i < leaf.NumKeys && leaf.Keys[i] == key { //if KEY already exists! just modify the value (this is the update operation)
		leaf.Values[i] = value
		return true
	}

	for j := leaf.NumKeys; j > i; j-- { //shift over all values to the right of the insertion index
		leaf.Keys[j] = leaf.Keys[j-1]
		leaf.Values[j] = leaf.Values[j-1]
	}

	leaf.Keys[i] = key //insert new key value pair
	leaf.Values[i] = value
	leaf.NumKeys++

	return false

}

func (tree *BTree) splitLeaf(leafBlockNum int, leaf *Node) error {

	mid := leaf.NumKeys / 2 //find middle index for split

	newBlockNum := tree.allocateBlock() //allocate new block for the new right block for the split

	newLeaf := &Node{ //create new node which will be set as the new block
		IsLeaf:      true,
		NumKeys:     leaf.NumKeys - mid, //number of keys we are moving to the new node
		Keys:        make([]int, tree.Order),
		Values:      make([][]byte, tree.Order),
		NextBlock:   leaf.NextBlock,
		ParentBlock: leaf.ParentBlock,
		IsDeleted:   make([]int, tree.Order),
	}

	copy(newLeaf.Keys, leaf.Keys[mid:leaf.NumKeys])     //copying over the corresponding keys to the new node
	copy(newLeaf.Values, leaf.Values[mid:leaf.NumKeys]) //copying over the corresponding values to the new node
	copy(newLeaf.IsDeleted, leaf.IsDeleted[mid:leaf.NumKeys])
	leaf.NumKeys = mid
	leaf.NextBlock = newBlockNum

	//now write the new node to the disk

	err := tree.writeNode(leafBlockNum, leaf) //write the leaf to the disk at its block number

	if err != nil {
		return err
	}

	err = tree.writeNode(newBlockNum, newLeaf) //write the new split leaf to the disk at its blkck number

	promoteKey := newLeaf.Keys[0] //take the first key in the new split right node and copy it to parent

	if leaf.ParentBlock == -1 {
		//promote key is now the root
		return tree.createNewRoot(leafBlockNum, newBlockNum, promoteKey)
	}

	return tree.insertIntoParent(leaf.ParentBlock, promoteKey, newBlockNum)
}

func (tree *BTree) createNewRoot(leftBlockNum int, rightBlockNum int, key int) error {

	//allocate block for the new node and create the root
	rootBlockNum := tree.allocateBlock()

	root := &Node{
		IsLeaf:      false,
		NumKeys:     1,
		Keys:        make([]int, tree.Order),
		ChildBlocks: make([]int, tree.Order+1),
		ParentBlock: -1,
		IsDeleted:   make([]int, tree.Order),
	}

	root.Keys[0] = key
	root.ChildBlocks[0] = leftBlockNum
	root.ChildBlocks[1] = rightBlockNum

	//write the root to the disk
	err := tree.writeNode(rootBlockNum, root)

	if err != nil {
		return err
	}

	//get the left child and update its parent block to the new root
	leftChild, _ := tree.readNode(leftBlockNum)
	leftChild.ParentBlock = rootBlockNum
	tree.writeNode(leftBlockNum, leftChild)

	//get the right child and update its parent block to the new root
	rightChild, _ := tree.readNode(rightBlockNum)
	rightChild.ParentBlock = rootBlockNum
	tree.writeNode(rightBlockNum, rightChild)

	tree.RootBlockNum = rootBlockNum
	tree.Height++

	return nil
}

func (tree *BTree) insertIntoParent(parentBlockNum int, key int, newBlockNum int) error {
	//take a key and insert it into the parent at parentBlockNum

	parent, err := tree.readNode(parentBlockNum)

	if err != nil {
		return err
	}

	i := sort.SearchInts(parent.Keys[:parent.NumKeys], key) //finding the index of where the key should be placed in the parent keys

	for j := parent.NumKeys; j > i; j-- {
		parent.Keys[j] = parent.Keys[j-1]               //shift all keys greater than our insertion key to the right
		parent.ChildBlocks[j+1] = parent.ChildBlocks[j] //?
	}

	parent.Keys[i] = key //put in new key
	parent.ChildBlocks[i+1] = newBlockNum
	parent.NumKeys++

	//update new childs parentBlock
	newChild, _ := tree.readNode(newBlockNum)
	newChild.ParentBlock = parentBlockNum
	tree.writeNode(newBlockNum, newChild)

	//write the parent back to the disk after updates are complete
	err = tree.writeNode(parentBlockNum, parent)

	if err != nil {
		return err
	}

	if parent.NumKeys > tree.Order-1 {
		return tree.splitInternal(parentBlockNum, parent)
	}

	return nil
}

func (tree *BTree) splitInternal(nodeBlockNum int, node *Node) error {

	mid := node.NumKeys / 2
	promoteKey := node.Keys[mid] //key we are moving 'promoting' to the parent

	rightBlockNum := tree.allocateBlock() //create new block for new node we are making

	rightNode := &Node{ //new node
		IsLeaf:      false,
		NumKeys:     node.NumKeys - mid - 1,
		Keys:        make([]int, tree.Order),
		ChildBlocks: make([]int, tree.Order+1),
		ParentBlock: node.ParentBlock,
	}

	//fill in the new node with all values to the right of the promote key
	copy(rightNode.Keys, node.Keys[mid+1:node.NumKeys])
	copy(rightNode.ChildBlocks, node.ChildBlocks[mid+1:node.NumKeys+1])

	for i := 0; i <= rightNode.NumKeys; i++ {
		//iterate through all the keys in the new node and assign the child's parent this new right node
		child, _ := tree.readNode(rightNode.ChildBlocks[i])
		child.ParentBlock = rightBlockNum
		tree.writeNode(rightNode.ChildBlocks[i], child)
	}

	//update the number of keys for the node since we split it
	node.NumKeys = mid
	clear(node.Keys[mid:])
	clear(node.ChildBlocks[mid+1:])

	//flush back to the disk
	tree.writeNode(nodeBlockNum, node)
	tree.writeNode(rightBlockNum, rightNode)

	if node.ParentBlock == -1 {
		return tree.createNewRoot(nodeBlockNum, rightBlockNum, promoteKey)
	}

	return tree.insertIntoParent(node.ParentBlock, promoteKey, rightBlockNum) //insert the promote key into the parent

}

func (tree *BTree) Delete(key int) (bool, error) { //tombstone deletion

	if tree.RootBlockNum == -1 {
		return false, nil
	}

	leafBlockNum, err := tree.findLeafBlock(key) //get the block number of the key we are trying to delete

	if err != nil {
		return false, err
	}

	leaf, err := tree.readNode(leafBlockNum) //deserialize the block into a leaf node object in memory

	i := sort.SearchInts(leaf.Keys[:leaf.NumKeys], key) //find the index where the key is

	if i >= leaf.NumKeys || leaf.Keys[i] != key {
		return false, nil //key is not found
	} else if leaf.IsDeleted[i] == 1 {
		return false, fmt.Errorf("Key is already marked as deleted. Not deleting.")
	} else {
		leaf.IsDeleted[i] = 1 //set at deleted
		tree.Size --
		tree.NumDeleted ++
		tree.writeNode(leafBlockNum, leaf)
		tree.WriteMetadata()

		if (100 * (tree.NumDeleted / tree.Size)) > (0.30 * 100) {
			tree.Compact()
		}

		return true, nil
	}
}

func (tree *BTree) Compact() {

	// Steps:
		// find leftmost leaf
		// follow its nextBlock pointers
		// continously gather all key,value pairs
		//continue until nextblock is undefined (we have reached the end)
	
	//then rebuild the tree
	
}


func getLeftmostLeaf() {
	
}
