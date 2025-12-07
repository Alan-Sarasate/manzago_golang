package main

import (
	"fmt"
)

func main() {

	// g) Ler quatro números inteiros e apresentar o resultado da adição e multiplicação, baseando-se na utilização do conceito da propriedade distributiva. Ou seja, se forem lidas as variáveis A, B, C, e D, devem ser somadas e multiplicadas A com B, A com C e A com D. Depois B com C, B com D e por fim C com D. Perceba que será necessário efetuar seis operações de adição e seis operações de multiplicação e apresentar doze resultados de saída.

	var a, b, c, d int

	fmt.Print("Informe um valor inteiro para A: ")
	fmt.Scan(&a)
	fmt.Print("Informe um valor inteiro para B: ")
	fmt.Scan(&b)
	fmt.Print("Informe um valor inteiro para C: ")
	fmt.Scan(&c)
	fmt.Print("Informe um valor inteiro para D: ")
	fmt.Scan(&d)

	fmt.Printf("A + B = %d\nA + C = %d\nA + D = %d\nB + C = %d\nB + D = %d\nC + D = %d\n", a+b, a+c, a+d, b+c, b+d, c+d)
	fmt.Printf("A * B = %d\nA * C = %d\nA * D = %d\nB * C = %d\nB * D = %d\nC * D = %d\n", a*b, a*c, a*d, b*c, b*d, c*d)

}
