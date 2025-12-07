package main

import (
	"fmt"
	"math"
)

func main() {

	// l) Elaborar um programa que efetue a leitura de três valores (A, B e C) e apresente como resultado final à soma dos quadrados dos três valores lidos.

	var a, b, c float64

	fmt.Print("Informe um valor numérico para A: ")
	fmt.Scan(&a)
	fmt.Print("Informe um valor numérico para B: ")
	fmt.Scan(&b)
	fmt.Print("Informe um valor numérico para C: ")
	fmt.Scan(&c)

	soma_quadrados := math.Pow(a, 2) + math.Pow(b, 2) + math.Pow(c, 2)

	fmt.Printf("A soma dos quadrados de %.2f, %.2f e %.2f é: %.2f", a, b, c, soma_quadrados)
}
