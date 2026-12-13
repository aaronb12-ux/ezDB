package main

import (
	"fmt"
	//"log/slog"
	"time"
	
)

func main() {


	db, _ := Open("EZ.db", 4096, 4)

	start := time.Now()
	_ = db.Put(1, []byte("item1"))
	fmt.Println("Insert 1:", time.Since(start))

	start = time.Now()
	_ = db.Put(2, []byte("item2"))
	fmt.Println("Insert 2:", time.Since(start))

}





