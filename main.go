package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Ingresa una frase o texto:")
	reader := bufio.NewReader(os.Stdin)
	texto, _ := reader.ReadString('\n')
	texto = strings.ToLower(texto)
	texto = strings.TrimSpace(texto)
	palabras := strings.Fields(texto)

	contador := make(map[string]int)

	for _, palabra1 := range palabras {
		contador[palabra1]++
	}

	fmt.Println("\nNumero de palabras en la frase:")
	for palabra, cantidad := range contador {
		fmt.Printf("%s: %d\n", palabra, cantidad)
	}

	var mas_repetida string
	max := 0

	for palabra, cantidad := range contador {
		if cantidad > max {
			max = cantidad
			mas_repetida = palabra
		}
	}

	fmt.Println("\nPalabra mas repetida:")
	fmt.Printf("%s %d veces\n", mas_repetida, max)
}
