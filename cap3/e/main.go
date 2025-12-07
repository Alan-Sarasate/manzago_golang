package main

import (
	"fmt"
)

func main() {

	// e) Efetuar o cálculo e a apresentação do valor de uma prestação em atraso, utilizando a fórmula PRESTACAO ← VALOR + (VALOR * TAXA/100) * TEMPO).

	var valor, taxa float64
	var tempo int
	fmt.Print("Informe o valor da parcela: ")
	fmt.Scan(&valor)
	fmt.Print("Informe o tempo de atraso (em dias): ")
	fmt.Scan(&tempo)
	fmt.Print("Informe a taxa de atraso: ")
	fmt.Scan(&taxa)

	prestacao := valor + (valor * (taxa / 100) * float64(tempo))

	fmt.Printf("O valor da prestação com a taxa aplicada: R$ %.2f", prestacao)
}
