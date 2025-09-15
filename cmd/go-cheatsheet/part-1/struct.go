package main

import "fmt"

type User struct {
    Nama string
    Umur int
}

func main() {
    user := User{Nama: "Filip", Umur: 21}
    fmt.Println(user.Nama, user.Umur)
}
