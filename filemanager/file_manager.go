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


	f := fm.openedFile //open the file

	offset := int64(blk.Number * fm.blocksize) //get the offset in the file (this is where we begin our write)

	_, err := f.Seek(offset, 0) //seeking to the offset relative to the origin

	if err != nil { //if there is an error seeking to the offset
		return fmt.Errorf("error offsetting file %v", err) 
	}

	bytesWritten, err := f.WriteAt(p.Bytes(), offset) //writing to the file the bytes from the page

	if err != nil { //if there is an error writing the bytes
		return fmt.Errorf("error writing bytes to the file %v", err)
	}

	if bytesWritten != fm.blocksize { //if we do not write the appropriate amount of bytes
		return fmt.Errorf("incomplete write: expected %d bytes, wrote %d", fm.blocksize, bytesWritten)
	}

	/*
	newWriteEntry := ReadWriteLogEntry{ //create new writing log object
		Timestamp: time.Now(),
		BlockId: blk.Number,
		BytesAmount: bytesWritten,
		Bytes: string(p.bytes),
	}

	fm.writeLog = append(fm.writeLog, newWriteEntry)
	*/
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

func (fm *Filemgr) CloseFile(filename string) error {

	file := fm.GetOpenedFile()
	if file == nil {
		return os.ErrNotExist
	}

	err := file.Close()
	return err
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

