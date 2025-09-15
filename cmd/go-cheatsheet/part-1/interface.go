package main

import "fmt"

type BisaNgomong interface {
    Ngomong()
}

type Anjing struct{}

func (a Anjing) Ngomong() {
    fmt.Println("Guk guk")
}

func main() {
    var hewan BisaNgomong = Anjing{}
    hewan.Ngomong()
}
