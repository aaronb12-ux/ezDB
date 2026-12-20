package main

import (
	"fmt"
	//"log/slog"
	//"time"
	
)

func main() {


	db, _ := Open("EZ.db", 4096, 4)

	e1 := db.Put(0, []byte("coolio"))

	if e1 != nil {
		fmt.Printf("error putting in value 0 %v", e1)
	} else {
		fmt.Println("inserted value 0 into the tree")
	}

	value0, found0 := db.Get(0)

	if found0 {
		fmt.Printf("we found %v in the tree", string(value0))
	}


	e2 := db.Put(1, []byte("hiiiii"))

	if e2 != nil {
		fmt.Printf("error putting in value 0 %v", e2)
	} else {
		fmt.Println("inserted value 1 into the tree")
	}

	value1, found1 := db.Get(1)

	if found1 {
		fmt.Printf("we found %v in the tree", string(value1))
	}












	
}





