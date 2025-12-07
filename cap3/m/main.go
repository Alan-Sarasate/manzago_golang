package main

import (
	"fmt"
	"math"
)

func main() {

	// m) Elaborar um programa que efetue a leitura de três valores (A,B e C) e apresente como resultado final o quadrado da soma dos três valores lidos.

	var a, b, c float64

	fmt.Print("Informe um valor numérico para A: ")
	fmt.Scan(&a)
	fmt.Print("Informe um valor numérico para B: ")
	fmt.Scan(&b)
	fmt.Print("Informe um valor numérico para C: ")
	fmt.Scan(&c)

	fmt.Printf("O quadrado da soma de %.2f, %.2f e %.2f é: %.2f", a, b, c, math.Pow(a+b+c, 2))
}
