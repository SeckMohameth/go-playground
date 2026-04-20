# Go Language Tutorial

Go (Golang) is a statically typed, compiled programming language designed by Google. It's known for simplicity, efficiency, and built-in concurrency support. This tutorial covers fundamentals with executable examples. Copy code snippets into `main.go` and run `go run main.go`.

## 1. Hello World

Basic program structure:

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

**Run it:** Save as `main.go` and execute `go run main.go`.

## 2. Variables and Types

Go has strong typing. Declare with `var` or short `:=`.

```go
package main

import "fmt"

func main() {
    var a int = 42        // Explicit
    b := "hello"          // Inference
    c, d := 3.14, true    // Multiple

    fmt.Println(a, b, c, d)
}
```

Types: `int`, `float64`, `string`, `bool`, `byte`, `rune`.

## 3. Functions

Functions start with `func`. Multiple returns common.

```go
package main

import "fmt"

func add(x int, y int) int {
    return x + y
}

func swap(a, b string) (string, string) {
    return b, a
}

func main() {
    fmt.Println(add(42, 13))
    x, y := swap("hello", "world")
    fmt.Println(x, y)
}
```

## 4. Control Structures

`if`, `for` (no `while`), `switch`.

```go
package main

import (
    "fmt"
    "math"
)

func sqrt(x float64) string {
    if x < 0 {
        return sqrt(-x) + "i"
    }
    return fmt.Sprint(math.Sqrt(x))
}

func main() {
    fmt.Println(sqrt(2))
    fmt.Println(sqrt(-2))

    // For loop
    sum := 0
    for i := 0; i < 10; i++ {
        sum += i
    }
    fmt.Println(sum)

    // Switch
    switch os := "Darwin"; os {  // No fallthrough by default
    case "Darwin":
        fmt.Println("macOS")
    }
}
```

## 5. Structs and Methods

Custom types with methods.

```go
package main

import "fmt"

type Vertex struct {
    X, Y float64
}

func (v Vertex) Abs() float64 {
    return v.X*v.X + v.Y*v.Y
}

func (v *Vertex) Scale(f float64) {  // Pointer receiver for mutation
    v.X *= f
    v.Y *= f
}

func main() {
    v := Vertex{3, 4}
    fmt.Println(v.Abs())

    v.Scale(10)
    fmt.Println(v.Abs())
}
```

## 6. Arrays, Slices, Maps

Dynamic: slices/maps.

```go
package main

import "fmt"

func main() {
    var a [2]string      // Array
    a[0] = "Hello"
    a[1] = "World"
    fmt.Println(a[0], a[1])

    s := []struct {      // Slice
        Name string
        Value int
    }{
        {"A", 1},
        {"B", 2},
    }
    fmt.Println(s)

    m := map[string]int{  // Map
        "one": 1,
        "two": 2,
    }
    fmt.Println(m["one"])
}
```

## 7. Pointers

Like C, but no pointer arithmetic.

```go
package main

import "fmt"

func main() {
    x := 1
    p := &x      // & = address
    fmt.Println(*p)  // * = dereference
    *p = 2
    fmt.Println(x)
}
```

## 8. Concurrency: Goroutines and Channels

Go's killer feature.

```go
package main

import (
    "fmt"
    "time"
)

func say(s string) {
    for i := 0; i < 3; i++ {
        time.Sleep(100 * time.Millisecond)
        fmt.Println(s)
    }
}

func main() {
    go say("world")  // goroutine
    say("hello")
}

// Channels
func fib(c chan int, n int) {
    x, y := 0, 1
    for i := 0; i < n; i++ {
        c <- x
        x, y = y, x+y
    }
    close(c)
}

func main() {
    c := make(chan int, 10)
    go fib(c, 10)
    for x := range c {
        fmt.Println(x)
    }
}
```

## 9. Modules and Packages

Initialize: `go mod init example.com/mod`. Import external: `go get github.com/gin-gonic/gin`.

## 10. Error Handling

No exceptions; use `error` type.

```go
package main

import (
    "errors"
    "fmt"
)

func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}

func main() {
    result, err := divide(10, 0)
    if err != nil {
        fmt.Println(err)
        return
    }
    fmt.Println(result)
}
```

## Next Steps

- Install Go: https://go.dev/doc/install
- Tour: https://go.dev/tour/
- Effective Go: https://go.dev/doc/effective_go
- Build: `go build`, Test: `go test`

Experiment in this playground! Edit `main.go` with examples above.
