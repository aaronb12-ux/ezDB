package main

import (
	"fmt"
	//"log/slog"
	
)

func main() {


	db, err := Open("EZ.db", 4096, 4)

	if err != nil {
		fmt.Println("Error creating database file")
	}

	err0 := db.Put(0, []byte("entry 1"))

	if err0 != nil {
		fmt.Println("error adding entry 0")
	}

	value0, found0 := db.Get(0)

	if !found0 {
		fmt.Print("error getting value 0")
	} else {
		fmt.Println("we got", string(value0))
	}



	err1 := db.Put(1, []byte("entry 2"))

	if err1 != nil {
		fmt.Println("error adding entry 1")
	} else {
		fmt.Println("added entry 1")
	}

	value1, found1 := db.Get(1)

	if found1 {
		fmt.Println("we got", string(value1))
	}





	


}





