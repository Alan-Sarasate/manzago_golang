package main

import (
	"fmt"
)

func main() {

	// f) Ler dois valores (inteiros, reais ou caracteres) para as variáveis A e B, e efetuar a troca dos valores de forma que a variável A passe a possuir o valor da variável B e a variável B passe a possuir o valor da variável A. Apresentar os valores trocados

	var a, b int

	fmt.Print("Informe um valor inteiro para A: ")
	fmt.Scan(&a)
	fmt.Print("Informe um valor inteiro para B: ")
	fmt.Scan(&b)

	a = a + b
	b = a - b
	a = a - b

	fmt.Printf("Novo valor de A: %d, Novo valor de B: %d", a, b)
}
