package main

import (
	"fmt"

	"github.com/casbin/casbin/v2/persist"
	entadapter "github.com/casbin/ent-adapter"
)

func main() {
	var adapter interface{} = &entadapter.Adapter{}

	_, ok := adapter.(persist.UpdatableAdapter)
	if ok {
		fmt.Println("Adapter supports UpdatePolicy")
	} else {
		fmt.Println("Adapter DOES NOT support UpdatePolicy")
	}

	// Also check BatchAdapter just in case
	_, ok = adapter.(persist.BatchAdapter)
	if ok {
		fmt.Println("Adapter supports BatchAdapter")
	}
}
