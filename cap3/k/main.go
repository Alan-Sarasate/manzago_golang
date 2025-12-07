package main

import (
	"fmt"
)

func main() {

	// k) Elaborar um programa que efetue a apresentação do valor da conversão em dólar de um valor lido em real. O programa deve solicitar o valor da cotação do dólar e também a quantidade de reais disponível com o usuário, para que seja apresentado o valor em moeda americana.

	var valor, cotacao float64

	fmt.Print("Informe o valor em Reais (R$): ")
	fmt.Scan(&valor)
	fmt.Print("Informe a cotação: ")
	fmt.Scan(&cotacao)

	valor_em_dolares := valor / cotacao

	fmt.Printf("O valor convertido em Dóllares é: $%.2f", valor_em_dolares)
}
