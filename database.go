package main


import (
	"errors"
	"aaron/ezDB/btree"
	"aaron/ezDB/filemanager"
	"fmt"

)


type Database struct {
	tree *btree.BTree
	fileMgr *filemanager.Filemgr
}

func Open(filename string, blockSize int, order int) (*Database, error) {

	//create filemgr
	fileMgr := filemanager.NewFileMgr(blockSize, filename)

	//create b+tree
	tree, err := btree.MakeTree(order, fileMgr)

	if err != nil {
    return nil, fmt.Errorf("error reading/creating tree: %w", err)
	}		

	return &Database{
		tree: tree,
		fileMgr: fileMgr,
	}, nil
}


func (db *Database) Put(key int, value []byte) error {

	if value == nil {
		return errors.New("value cannot be nil")
	}

	err := db.tree.Insert(key, value)

	if err != nil {
		return err
	}

	return nil
}


func (db *Database) Get(key int) ([]byte, bool) {

	value, found, err := db.tree.Get(key)

	if err != nil {
		return nil, false
	}

	return value, found
}

func (db *Database) Delete(key int) (bool, error) {
	deleted, err := db.tree.Delete(key)

	if err != nil {
		return false, err
	}

	return deleted, nil
}

func (db *Database) Size() int {
	return db.tree.Size
}

func (db *Database) Close() error {
    if db.fileMgr == nil || db.fileMgr.GetOpenedFile() == nil {
        return nil
    }

    if err := db.tree.WriteMetadata(); err != nil {
        return fmt.Errorf("failed to write metadata: %w", err)
    }

    if err := db.fileMgr.GetOpenedFile().Close(); err != nil {
        return fmt.Errorf("failed to close database file: %w", err)
    }

    return nil
}

type Stats struct {
	Size int
	Height int
	Order int
	NextBlock int
}

func (db *Database) Stats() Stats {
	return Stats{
		Size: db.tree.Size,
		Height: db.tree.Height,
		Order: db.tree.Order,
		NextBlock: db.tree.NextBlock,
	}
}