package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Quiz")
	fmt.Println("O jogo terá 5 perguntas, cada resposta correta conta como 2 pontos e errada 1 ponto.")

	perguntas := [10]string{
		"Qual é o maior planeta do Sistema Solar?",
		"Em que continente fica o Egito?",
		"Quem pintou a Mona Lisa?",
		"Qual é o resultado de 9 × 8?",
		"Qual é o elemento químico representado pelo símbolo ‘O’?",
		"Qual é a capital da França?",
		"Em que ano o homem pisou na Lua pela primeira vez?",
		"Quantos continentes existem no planeta Terra?",
		"Quem escreveu 'Dom Quixote'?",
		"Qual é o animal terrestre mais rápido do mundo?",
	}

	correta := [10]string{
		"Júpiter",
		"África",
		"Leonardo da Vinci",
		"72",
		"Oxigênio",
		"Paris",
		"1969",
		"7",
		"Miguel de Cervantes",
		"Guepardo",
	}

	usadas := map[int]bool{}

	pontos := 0

	perguntas_escolhidas := [5]int{}
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Println()
	fmt.Println("Escolha 5 números entre 1 a 10")
	for i := 0; i < 5; i++ {
		scanner.Scan()
		escolhida := scanner.Text()
		escolhida = strings.TrimSpace(escolhida)
		num, err := strconv.ParseInt(escolhida, 10, 64)

		if err != nil {
			fmt.Println("A sua escolha deve ser um número inteiro")
			i--
			continue
		}

		if usadas[int(num)] {
			fmt.Println("Você já escolheu esse número, tente outro.")
			i--
			continue
		}
		usadas[int(num)] = true

		if num < 1 || num > 10 {
			fmt.Println("O número deve estar entre 1 e 10")
			i--
			continue
		}

		perguntas_escolhidas[i] = int(num) - 1
	}

	perguntas_erradas := []string{}
	erradas := []string{}

	for _, i := range perguntas_escolhidas {
		fmt.Println(perguntas[i])
		scanner.Scan()
		resposta := strings.TrimSpace(scanner.Text())
		if strings.EqualFold(resposta, correta[i]) {
			pontos += 2
		} else {
			pontos += 1
			perguntas_erradas = append(perguntas_erradas, perguntas[i])
			erradas = append(erradas, correta[i])
		}
	}
	fmt.Printf("Você fez %d pontos! \n", pontos)
	fmt.Println()
	fmt.Printf("Você errou as seguintes perguntas: \n")
	for _, i := range perguntas_erradas {
		fmt.Println(i)
	}
	fmt.Println()
	fmt.Printf("As corretas dessas questões eram: \n")
	for _, i := range erradas {
		fmt.Println(i)
	}
}
