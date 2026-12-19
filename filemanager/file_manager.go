package filemanager

import (
	"fmt"
	"log"
	"os"
	"time"
	"io"
)

type Filemgr struct {
	blocksize int //how big each chunk of data should be
	filename string
	openedFile *os.File //file currently in use
	readLog []ReadWriteLogEntry
	writeLog []ReadWriteLogEntry
}


type ReadWriteLogEntry struct {
	Timestamp time.Time
	BlockId int
	BytesAmount int
	Bytes string
}

func NewFileMgr(blocksize int, filename string) *Filemgr {
	return &Filemgr{
		blocksize: blocksize,
		filename: filename,
	}
}

func (fm *Filemgr) Read(blk *BlockID, p *Page) error {

	if fm.openedFile == nil {
		return fmt.Errorf("database file is not open")
	}

	f := fm.openedFile

	offset := int64(blk.Number * fm.blocksize)

	bytesRead, err := f.ReadAt(p.Bytes(), offset)

	if err != nil && err != io.EOF {
		return fmt.Errorf("failed to read block %v: %w", blk, err)
	}

	if bytesRead != fm.blocksize {
		return fmt.Errorf(
			"incomplete read: expected %d bytes, got %d",
			fm.blocksize,
			bytesRead,
		)
	}


	/*
	newReadEntry := ReadWriteLogEntry{ //create new read log object
		Timestamp: time.Now(),
		BlockId: blk.Number,
		BytesAmount: bytesRead,
		Bytes: string(p.bytes),
	}

	fm.readLog = append(fm.readLog, newReadEntry)
	*/

	return nil
}


func (fm *Filemgr) Write(blk *BlockID, p *Page) error {
    
	if fm.openedFile == nil {
		fmt.Println("error here...")
        return fmt.Errorf("database file is not open")
    }

    offset := int64(blk.Number) * int64(fm.blocksize)

    bytesWritten, err := fm.openedFile.WriteAt(p.Bytes(), offset)
    if err != nil {
		fmt.Println("error here...")
        return fmt.Errorf("error writing bytes to file: %w", err)
    }

    if bytesWritten != fm.blocksize {
		fmt.Println("error here...")
        return fmt.Errorf("incomplete write: expected %d bytes, wrote %d",
            fm.blocksize, bytesWritten)
    }

    return nil
}

func (fm *Filemgr) OpenFile(filename string) *os.File  {

	n, err := os.OpenFile(filename, os.O_RDWR|os.O_CREATE, 0644) //open the file
 
	fm.openedFile = n 

	if err != nil {
		log.Fatalf("error opening file %v", err)
	}

	return fm.openedFile

}

func (fm *Filemgr) GetWriteLog() []ReadWriteLogEntry {
	return fm.writeLog
}

func (fm *Filemgr) GetReadLog() []ReadWriteLogEntry {
	return fm.readLog
}

func (fm *Filemgr) Filename() string {
	return fm.filename
}

func (fm *Filemgr) BlockSize() int {
	return fm.blocksize
}

func (fm *Filemgr) GetOpenedFile() *os.File {
    return fm.openedFile
}

