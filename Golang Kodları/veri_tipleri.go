package main

import (
	"fmt"
	"strconv"
)

func main() {
	var age int = 22
	fmt.Println(age)

	var age2 int16 = 50
	fmt.Println(age2)

	var a uint16 = 400
	fmt.Println(a)

	var pi_math float32 = 3.457475
	fmt.Println(pi_math)

	var bilmem float64 = 1.03949349
	fmt.Println(bilmem)

	var maraba string = "merhaba"
	fmt.Println(maraba)

	var dogrumu bool = true
	fmt.Println(dogrumu)

	var yanlısmı bool
	println(yanlısmı)

	var x int = 10
	fmt.Println(x)

	var y float64 = float64(x)
	fmt.Println(x)
	fmt.Println(y)

	var z float64 = 2.88
	var w int64 = int64(z)
	fmt.Println(w)

	var num = 1000
	var sayı string = fmt.Sprintf("%d", num)
	fmt.Println(sayı)

	var sayı2 string = "200"
	var num2 int
	fmt.Sscanf(sayı2, "%d", num2)
	fmt.Println(num2)
	numstr := "123"
	numint, err := strconv.Atoi(numstr)
	if err != nil {

		fmt.Println("Hata alındı :", err)
	}
	fmt.Println(numint)

	numint2 := 645
	numstr2 := strconv.Itoa(numint2)
	fmt.Println(numstr2)

	floatval2 := 2.4344
	floatstr2 := strconv.FormatFloat(floatval2, 'f', 5, 64)
	fmt.Println(floatstr2)

	fmt.Printf("floatval2 değişkeninin türü: %T\n", floatval2)
	fmt.Printf("floatstr2 değişkeninin türü: %T\n", floatstr2)
}
