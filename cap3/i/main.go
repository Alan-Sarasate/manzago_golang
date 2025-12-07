package main

import (
	"fmt"
	"math"
)

func main() {

	// i) Ler dois inteiros (variáveis A e B) e imprimir o resultado do quadrado da diferença do primeiro valor pelo segundo.

	var a, b int
	fmt.Print("Informe um valor inteiro A: ")
	fmt.Scan(&a)
	fmt.Print("Informe um valor inteiro B: ")
	fmt.Scan(&b)

	diferenca := a - b

	fmt.Printf("O quadrado da diferença entre %d e %d é: %.0f", a, b, math.Pow(float64(diferenca), 2))

}
