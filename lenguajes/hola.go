package main

import (
"fmt"
"runtime"
)

func main() {
fmt.Printf("Hola desde Go (%s)\n", runtime.Version())
}
