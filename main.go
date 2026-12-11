package main

import (
	"fmt"
	
)

func main() {


	db, err := Open("ez.db", 4096, 4)

	if err != nil {
		fmt.Println("Error creating the DB")
	}

	e1 := db.Put(1, []byte("Cosmoooo!"))

	if e1 != nil {
		fmt.Println("Error inserting...")
	}

	g1, found := db.Get(1)

	if found {
		fmt.Println("we got", string(g1))
	}
}





