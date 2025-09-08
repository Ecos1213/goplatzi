package main

import "fmt"

func main() {
	nombre := "Amin"
	edad := 40

	if nombre == "Amin" {
		fmt.Println("Hola, Amin")
	} else { // el else tiene que estar despues de la llave de if si no dara un error
		fmt.Println("Hola desconocido")
	}

	if edad >= 18 {
		fmt.Println("Ya puedes votar!")
	}

	//El operador "%" se usa para verificar el residuo de una división, lo que puede ayudarte a determinar ciertos comportamientos, como saber si un número es par o impar:
	if 8%2 == 0 {
		fmt.Println("El 8 es par")
	} else {
		fmt.Println("El 8 es impar")
	}

	//En Go puedes declarar variables directamente dentro del condicional if, facilitando el manejo interno y aislado de variables temporales:
	if numero := 9; numero < 0 {
		fmt.Println("Número negativo")
	} else if numero < 10 {
		fmt.Println("Número es de un solo dígito")
	} else {
		fmt.Println("Número mayor a nueve")
	}

}
