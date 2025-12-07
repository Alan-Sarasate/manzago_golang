package main

import (
	"fmt"
)

func main() {

	// d)  Efetuar o cálculo da quantidade de litros de combustível gasta em uma viagem, utilizando um automóvel que faz 12 Km por litro. Para obter o cálculo, o usuário deve fornecer o tempo gasto (TEMPO) e a velocidade média (VELOCIDADE) durante a viagem. Desta forma, será possível obter a distância percorrida com a fórmula DISTANCIA ← TEMPO * VELOCIDADE. Possuindo o valor da distância, basta calcular a quantidade de litros de combustível utilizada na viagem com a fórmula LITROS_USADOS ← DISTANCIA / 12. Ao final, o programa deve apresentar os valores da velocidade média (VELOCIDADE), tempo gasto na viagem (TEMPO), a distancia percorrida (DISTANCIA) e a quantidade de litros (LITROS_USADOS) utilizada na viagem.

	const consumo float64 = 12
	var tempo, velocidade_media float64
	fmt.Print("Informe o tempo gasto (em horas): ")
	fmt.Scan(&tempo)
	fmt.Print("Informe a velocidade média (em km/h): ")
	fmt.Scan(&velocidade_media)

	distancia := tempo * velocidade_media

	litros_usados := distancia / consumo

	fmt.Printf("Velocidade média: %.2f km/h, Tempo gasto: %.2f h, Distância percorrida: %.2f km, Quantidade de litros usados: %.2f L", velocidade_media, tempo, distancia, litros_usados)
}
