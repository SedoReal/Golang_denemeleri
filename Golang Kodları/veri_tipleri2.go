package main

import "fmt"

func main() {
	fmt.Println("Kafe Sipariş Uygulamasına Hoş Geldiniz")
	var custemerName string = "mehmet"
	var drink string = "latte"
	var adet int = 2
	var price float64 = 134.99
	var isMember bool = true
	fmt.Println("-------------------------------------------")
	fmt.Printf("müşteri: %s\n", custemerName)
	fmt.Printf("Sipariş %d adet %s", adet, drink)
	fmt.Printf("birim Fiyat : %.2f₺\n", price)
	total := price * float64(adet)
	if isMember {
		fmt.Println("Üyelik İndirimi Uygulanılınıyor (&10)")
		total = total * 0.9

	}
	fmt.Printf("toplam tutar: %.2f₺\n", total)

}
