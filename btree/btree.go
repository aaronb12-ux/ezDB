package btree

import (
	"aaron/ezDB/filemanager"
	"encoding/binary"
	"fmt"
	"os"
)

const (
	INT_SIZE = 4 //size of an integer in bytes for serialization
)

// initializing the tree
func MakeTree(order int, fileMgr *filemanager.Filemgr) (*BTree, error) {

	if order < 3 {
		return nil, fmt.Errorf("B+ tree order must be at least 3")
	}

	_, err := os.Stat(fileMgr.Filename())
	fileMgr.OpenFile(fileMgr.Filename())

	if err == nil { //DOES exist

		metadata, err := readMetadata(0, fileMgr)
		if err != nil {
			return nil, err
		}

		return &BTree{
			FileMgr:      fileMgr,
			RootBlockNum: metadata.RootBlockNum,
			Order:        metadata.Order,
			Size:         metadata.Size,
			Height:       metadata.Height,
			NextBlock:    metadata.NextBlock,
			NumDeleted: metadata.NumDeleted,
		}, nil
	}

	//DOES NOT EXIST

	tree := &BTree{
		FileMgr:      fileMgr,
		RootBlockNum: -1,
		Order:        order,
		Size:         0,
		Height:       0,
		NextBlock:    1,
		NumDeleted:   0,
	}

	if err := tree.WriteMetadata(); err != nil {
		return nil, fmt.Errorf("error writing metadata")
	}

	return tree, nil
}

func (tree *BTree) allocateBlock() int {
	blockNum := tree.NextBlock
	tree.NextBlock++
	return blockNum
}

func (tree *BTree) serializeNode(node *Node, page *filemanager.Page) error {

	offset := 0

	isLeafByte := byte(0)
	if node.IsLeaf {
		isLeafByte = byte(1)
	}

	page.Write(offset, []byte{isLeafByte})

	offset += 1

	//node's keys
	numberOfKeysAsBytes := make([]byte, INT_SIZE)                         //bytes buffer -> represents the number of keys the node has
	binary.BigEndian.PutUint32(numberOfKeysAsBytes, uint32(node.NumKeys)) //puts the number of keys into the containe (bytes array), converted to bytes
	page.Write(offset, numberOfKeysAsBytes)                               //write the bytes to the page at the offset...
	offset += INT_SIZE                                                    //update the offset...

	//node's nextblock
	nextBlockBytes := make([]byte, INT_SIZE)                           //bytes buffer
	binary.BigEndian.PutUint32(nextBlockBytes, uint32(node.NextBlock)) //putting the nextblock number into the byte buffer from above
	page.Write(offset, nextBlockBytes)                                 //write to the page at the offset the nextBlockBytes we just allocated
	offset += INT_SIZE

	//node's parentblock
	parentBlockBytes := make([]byte, INT_SIZE)
	binary.BigEndian.PutUint32(parentBlockBytes, uint32(node.ParentBlock)) //putting the parent block number into the buffer above
	page.Write(offset, parentBlockBytes)
	offset += INT_SIZE

	//Now write the keys to the page...

	for i := 0; i < node.NumKeys; i++ {

		keyBytes := make([]byte, INT_SIZE)                         //create 4 byte buffer [[], [], [], []]
		binary.BigEndian.PutUint32(keyBytes, uint32(node.Keys[i])) //write key number to the above buffer
		page.Write(offset, keyBytes)                               //write the allocated bytes to the page
		offset += INT_SIZE

	}

	//now write the values
	if node.IsLeaf {

		for i := 0; i < node.NumKeys; i++ {

			lengthOfValue := len(node.Values[i]) //get the length of the value...

			lengthBytes := make([]byte, INT_SIZE) //create buffer

			binary.BigEndian.PutUint32(lengthBytes, uint32(lengthOfValue))

			page.Write(offset, lengthBytes)

			offset += INT_SIZE

			page.Write(offset, node.Values[i])

			offset += lengthOfValue

			//[[length][actual value][length][actual value][length][actual value]]

		}
	} else {

		for i := 0; i < node.NumKeys+1; i++ {

			childBlockBytes := make([]byte, INT_SIZE)

			binary.BigEndian.PutUint32(childBlockBytes, uint32(node.ChildBlocks[i]))

			page.Write(offset, childBlockBytes)

			offset += INT_SIZE
		}
	}

	if node.IsLeaf {

		for i := 0; i < node.NumKeys; i++ {
			deletedBytes := make([]byte, INT_SIZE)
			binary.BigEndian.PutUint32(deletedBytes, uint32(node.IsDeleted[i]))
			page.Write(offset, deletedBytes)
			offset += INT_SIZE
		}
	}
	return nil
}

func (tree *BTree) deserializeNode(page *filemanager.Page) (*Node, error) {

	node := &Node{}
	offset := 0

	isLeafBytes := make([]byte, 1)
	page.Read(offset, isLeafBytes)

	if isLeafBytes[0] == 1 {
		node.IsLeaf = true
	} else {
		node.IsLeaf = false
	}
	offset += 1

	numberOfKeysAsBytes := make([]byte, INT_SIZE)
	page.Read(offset, numberOfKeysAsBytes)
	node.NumKeys = int(binary.BigEndian.Uint32(numberOfKeysAsBytes))
	offset += INT_SIZE

	nextBlock := make([]byte, INT_SIZE)
	page.Read(offset, nextBlock)
	node.NextBlock = int(int32(binary.BigEndian.Uint32(nextBlock)))
	offset += INT_SIZE

	parentBlock := make([]byte, INT_SIZE)
	page.Read(offset, parentBlock)
	node.ParentBlock = int(int32(binary.BigEndian.Uint32(parentBlock)))
	offset += INT_SIZE

	node.Keys = make([]int, tree.Order)

	for i := 0; i < node.NumKeys; i++ {
		keyBytes := make([]byte, INT_SIZE)
		page.Read(offset, keyBytes)
		node.Keys[i] = int(binary.BigEndian.Uint32(keyBytes))
		offset += INT_SIZE
	}

	if node.IsLeaf {
		node.Values = make([][]byte, tree.Order)
		for i := 0; i < node.NumKeys; i++ {
			lengthOfValue := make([]byte, INT_SIZE)
			page.Read(offset, lengthOfValue)
			valLength := binary.BigEndian.Uint32(lengthOfValue)
			offset += INT_SIZE
			node.Values[i] = make([]byte, valLength)
			page.Read(offset, node.Values[i])
			offset += int(valLength)
		}
	} else {

		node.ChildBlocks = make([]int, tree.Order+1)
		for i := 0; i < node.NumKeys+1; i++ {
			childBlockBytes := make([]byte, INT_SIZE)
			page.Read(offset, childBlockBytes)
			node.ChildBlocks[i] = int(binary.BigEndian.Uint32(childBlockBytes))
			offset += INT_SIZE
		}
	}

	if node.IsLeaf {
		node.IsDeleted = make([]int, tree.Order)
		for i := 0; i < node.NumKeys; i++ {
			deletedBytes := make([]byte, INT_SIZE)
			page.Read(offset, deletedBytes)
			node.IsDeleted[i] = int(binary.BigEndian.Uint32(deletedBytes))
			offset += INT_SIZE
		}
	}

	return node, nil

}

func serializeMetadataBlock(metadata *MetaDataBlock, page *filemanager.Page) error {

	offset := 0
	fields := []uint32{
		uint32(metadata.RootBlockNum),
		uint32(metadata.Order),
		uint32(metadata.Size),
		uint32(metadata.Height),
		uint32(metadata.NextBlock),
		uint32(metadata.NumDeleted),
	}

	for _, field := range fields {
		buf := make([]byte, INT_SIZE)
		binary.BigEndian.PutUint32(buf, uint32(int32(field)))

		_, err := page.Write(offset, buf)
		if err != nil {
			return fmt.Errorf("failed to serialize metadata at off set %d: %w", offset, err)
		}

		offset += INT_SIZE
	}

	return nil
}

func deserializeMetadataBlock(page *filemanager.Page) (*MetaDataBlock, error) {
	metadata := &MetaDataBlock{}

	offset := 0

	fields := []*int{
		&metadata.RootBlockNum,
		&metadata.Order,
		&metadata.Size,
		&metadata.Height,
		&metadata.NextBlock,
		&metadata.NumDeleted,
	}

	for _, field := range fields {
		buf := make([]byte, INT_SIZE)

		numRead := page.Read(offset, buf)

		if numRead == 0 {
			return nil, fmt.Errorf("Read nothing for field: %d", field)
		}

		*field = int(int32(binary.BigEndian.Uint32(buf)))
		offset += INT_SIZE
	}

	return metadata, nil
}

func (tree *BTree) WriteMetadata() error {

	metadata := &MetaDataBlock{
		RootBlockNum: tree.RootBlockNum,
		Order:        tree.Order,
		Size:         tree.Size,
		Height:       tree.Height,
		NextBlock:    tree.NextBlock,
		NumDeleted:   tree.NumDeleted,
	}

	page := filemanager.MakePage(tree.FileMgr.BlockSize())
	err := serializeMetadataBlock(metadata, page)

	if err != nil {

		return err

	}

	blk := filemanager.MakeBlock(tree.FileMgr.Filename(), 0)
	return tree.FileMgr.Write(blk, page)
}

func (tree *BTree) writeNode(blockNum int, node *Node) error {

	page := filemanager.MakePage(tree.FileMgr.BlockSize())

	err := tree.serializeNode(node, page)

	if err != nil {
		return err
	}

	blk := filemanager.MakeBlock(tree.FileMgr.Filename(), blockNum)

	return tree.FileMgr.Write(blk, page)
}

func (tree *BTree) readNode(blocknum int) (*Node, error) {

	page := filemanager.MakePage(tree.FileMgr.BlockSize())

	blk := filemanager.MakeBlock(tree.FileMgr.Filename(), blocknum)

	err := tree.FileMgr.Read(blk, page)

	if err != nil {
		return nil, err
	}

	return tree.deserializeNode(page)
}

func readMetadata(blocknum int, fileMgr *filemanager.Filemgr) (*MetaDataBlock, error) {

	page := filemanager.MakePage(fileMgr.BlockSize())

	blk := filemanager.MakeBlock(fileMgr.Filename(), blocknum)

	err := fileMgr.Read(blk, page)

	if err != nil {
		fmt.Println("there was an error reading from the disk...")
		return nil, err
	}

	return deserializeMetadataBlock(page)
}

