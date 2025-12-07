package main

import (
	"fmt"
)

func main() {

	// b) Ler uma temperatura em graus Fahrenheit e apresentá-la convertida em graus Celsius. A fórmula de conversão é C ← (F - 32) * (5/9) , sendo F a temperatura em Fahrenheit e C a temperatura em Celsius

	var Fahrenheit float64
	fmt.Print("Informe a temperatura em graus Farenheint: ")
	fmt.Scan(&Fahrenheit)
	Celsius := (Fahrenheit - 32) * (5.0 / 9.0)
	fmt.Printf("Temperatura em Celsius: %.2fºC", Celsius)
}
