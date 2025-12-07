package main

import (
	"fmt"
)

func main() {

	// h) Elaborar um programa que calcule e apresente o volume de uma caixa retangular, por meio da fórmula VOLUME ← COMPRIMENTO * LARGURA * ALTURA.

	var comprimento, largura, altura float64

	fmt.Print("Informe o comprimento (em metros): ")
	fmt.Scan(&comprimento)
	fmt.Print("Informe a largura (em metros): ")
	fmt.Scan(&largura)
	fmt.Print("Informe a altura (em metros): ")
	fmt.Scan(&altura)

	volume := comprimento * largura * altura

	fmt.Printf("o volume da caixa retangular: %.2f metros cúbicos.", volume)
}
