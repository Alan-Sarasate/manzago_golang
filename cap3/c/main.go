package main

import (
	"fmt"
	"math"
)

func main() {

	// c) Calcular e apresentar o valor do volume de uma lata de óleo, utilizando a fórmula: Volume = PI * Raio** Altura

	var raio, altura float64
	fmt.Print("Informe o raio: ")
	fmt.Scan(&raio)
	fmt.Print("Informe a altura: ")
	fmt.Scan(&altura)
	volume := math.Pi * math.Pow(raio, 2) * altura
	fmt.Printf("O volume em m^3: %.2f", volume)
}
