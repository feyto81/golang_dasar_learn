package main

import "fmt"

func main() {
	var name string
	// bisa langsung name = 'Feyto FRIZKY DEWANGGA" karena kedetect string

	name = "Feyto Frizky Dewangga"
	fmt.Println(name)

	name = "Feyto Frizky Dewangga"
	fmt.Println(name)

	// ini langsung var nama variable tanpa tipe data karena Budi udah termasuk string
	var friendName = "Budi"
	fmt.Println(friendName)

	var age = 30
	fmt.Println(age)


	// tanpa var karena sudah diinisialisasi dengan := tapi jika variable setelahnya digunakan lagi maka tidak perlu := tapi = aja
	country := "Indonesia"
	fmt.Println(country)

	// multipe variable declaration
	var (
		firstName = "Feyto"
		lastName = "Dewangga"
	)

	// harus dipakai kalau tidak maka error
	fmt.Println(firstName)
	fmt.Println(lastName)
}