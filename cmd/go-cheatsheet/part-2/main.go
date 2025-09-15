package main

import (
	"fmt"
)

func main(){
	var a,b int
	fmt.Println("Masukkan Angka Pertama : ")
	fmt.Scan(&a)
	fmt.Print("Masukkan Angka Kedua : ")
	fmt.Scan(&b)

	hasil:= a+b 

	fmt.Println("Hasilnya : ", hasil)
}