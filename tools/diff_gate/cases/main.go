package main
import "fmt"
func marker() int {
    fmt.Println(7)
    return 0
}
func main() {
    _ = marker()
    fmt.Println(9)
}
