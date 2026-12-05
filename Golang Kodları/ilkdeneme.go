package main

import (
	"fmt"
)

var Version = "1.0"

var _project_name = "Birlikte Go"

func WhatVersion() {
	fmt.Println(Version)

}

func WhatName() {
	fmt.Println(_project_name)

}

func main() {
	fmt.Println("selam")
	fmt.Println("hello gooo")

	fmt.Print("hi ")
	fmt.Print("naber ")

	var name string = "hamza"
	var Name string = "muhammed"
	fmt.Println(name)
	fmt.Println(Name)

	var city = "gaziantep"
	fmt.Println(city)

	country := "türkiye"

	fmt.Println(country)
	var (
		age       int     = 11
		heigth    float32 = 1.64
		isStudent bool    = true
	)
	fmt.Println(age, heigth, isStudent)
	var (
		x int     = 170
		y float32 = 19
		z bool    = true
		w string  = "babababab baabbaa baağğğaa bum dıkdış dıkdışş"
	)
	fmt.Println(x, y, z, w)
	var (
		xx int = 10
		yy float32
		zz bool
		ww string
	)
	fmt.Println(xx, yy, zz, ww)

	name = "Sedo bro"
	fmt.Println(name)

	a, b, c := 1, 2.3, "aaa"
	fmt.Println(a, b, c)

	firstname, lastname := "Muhammed", "hamza"
	fmt.Println(firstname, lastname)

	const maksimumDenemeSayısı = 5
	fmt.Println(maksimumDenemeSayısı)
	const deneme_bittiğindeki_dakika_sayısı = 30
	fmt.Println(deneme_bittiğindeki_dakika_sayısı)
	const api = "sEdo_bro api plugin"
	fmt.Println(api)

	WhatVersion()
	WhatName()
}
