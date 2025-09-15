package main

import (
    "fmt"
    "os"
)

func main() {
    data, err := os.ReadFile("file-yang-gak-ada.txt")
    if err != nil {
        fmt.Println("Ups error:", err)
        return
    }
    fmt.Println(string(data))
}
