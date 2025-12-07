package main

import "fmt"

func main() {

	// a) Ler uma temperatura em graus Celsius e apresentá-la convertida em graus Fahrenheit. A fórmula de conversão é F ← (9 * C + 160) / 5, sendo F a temperatura em Fahrenheit e C a temperatura em Celsius.

	var Celsius float64
	fmt.Print("Informe a temperatura em graus Celsius:")
	fmt.Scan(&Celsius)
	Farenheit := (9*Celsius + 160) / 5
	fmt.Printf("Temperatura em Farenheit: %.2fºF", Farenheit)
}
