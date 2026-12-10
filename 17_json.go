//go:build ignore

// JSON. Only exported fields are encoded; tags set their names.
package main

import (
	"encoding/json"
	"fmt"
)

type Item struct {
	Name string `json:"name"`
	Qty  int    `json:"qty"`
}

func main() {
	data, err := json.Marshal(Item{"pen", 3})
	if err != nil {
		fmt.Println(err)
		return
	}
	var item Item
	err = json.Unmarshal(data, &item)
	fmt.Println(string(data), item.Qty, err)
}
