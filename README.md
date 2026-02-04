# Demo Library v2

A simple Go library demonstrating v2 module versioning.

## Installation

```bash
go get github.com/eslamelhusseiny/demo/v2
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/eslamelhusseiny/demo/v2"
)

func main() {
    calc := demo.New()
    result := calc.Add(5, 3)
    fmt.Println("5 + 3 =", result)
    
    greeting := demo.Greet("World")
    fmt.Println(greeting)
}
```

## Features

- Basic calculator operations
- Greeting functionality
- Proper v2 module versioning
