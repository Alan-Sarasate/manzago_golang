package main

import (
	"fmt"
)

func main() {

	// j) Elaborar um programa que efetue a apresentação do valor da conversão em real de um valor lido em dólar. O programa deve solicitar o valor da cotação do dólar e também a quantidade de dólares disponível com o usuário, para que seja apresentado o valor em moeda brasileira.

	var valor, cotacao float64

	fmt.Print("Informe o valor em dólares (USD$): ")
	fmt.Scan(&valor)
	fmt.Print("Informe a cotação: ")
	fmt.Scan(&cotacao)

	valor_em_reais := valor * cotacao

	fmt.Printf("O valor convertido em reais é: R$%.2f", valor_em_reais)
}
