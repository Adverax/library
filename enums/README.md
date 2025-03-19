# enums

This project provides a generic implementation of enums in Go.

## Installation

To install the package, use the following command:

```sh
go get github.com/adverax/enums
```

Usage
Here is an example of how to use the Enum type:

```go
package main

import (
	"fmt"
	"github.com/adverax/enums"
)

type color int

const (
	red color = iota
	green
	blue
)

var colors = enums.New(
	map[color]string{
		red:   "red",
		green: "green",
		blue:  "blue",
	},
)

func main() {
	clr, err := colors.Encode("green")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Encoded value:", clr)

	str, err := colors.Decode(green)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Decoded value:", str)
}
```
