package main

import "fmt"

func main() {
	// esto es una manera de hacer un for
	i := 1
	for i <= 10 {
		fmt.Println(i)
		i++ // incremento, puedes hacer esto para incrementar o puedes usar i += 1 o i = i + 1
	}

	fmt.Println("---------------")

	for numero := 0; numero < 3; numero++ { // se puede colcoar la inicializacion condicion e incremento del for de esta manera
		fmt.Println(numero)
	}

	for rango := range 3 { // el range quiere decir que va de un rango de valores hasta 3 o el numero que le coloquemos entonces lo que hace el for es ir de 0 hasta 3 de unr ango de 0 hasta 3
		fmt.Println("rango: ", rango)
	}

	for {
		fmt.Println("loop")
		break // el break interrupe el ciclo completamente por eso aparecera loop una vez, ademas veamos que el for no tiene condiciones ni incremento esto podria ser un ciclo infinito si no fuera por el break
		// en este ciclo podriamos colocar un if para interrumpir el ciclo for
	}

	for valor := range 6 {
		if valor%2 == 0 {
			continue // continue salta el ciclo al siguiente, por eso solo mostrara numeros imapres
		}
		fmt.Println(valor)
	}
}
