package main

import "fmt"

func main() {
	var cadena = "Inicial" // podemos declarar una variable con la palabra var sin el tipo de dato dejamos que el lenguaje interprete que es un String
	fmt.Println(cadena)

	var entero1, entero2 int = 10, 20 // asi podemos declarar mutliples variables de tipo int
	fmt.Println(entero1, entero2)     // asi podemos imprimir multiples variables
	// aunque sea un lenguaje tipado podemos imprimir enteros sin conversion de una cadena

	var booleano = true
	fmt.Println(booleano)

	var cadena2 string = "final" // tambien puedes declarar la variable con el tipo de dato en este caso seria string no es muy comun hacerlo asi, es mas comun sin el tipo de dato
	fmt.Println(cadena2)

	var enteroSimple int
	fmt.Println(enteroSimple) // si no se inicializa una variable tipo int lo que hace go es dejarlo con un valor por defecto como es int seria 0
	enteroSimple = 10         // podemos inicializar la variable despues de declararla
	fmt.Println(enteroSimple)

	frutas := "manzana" // esta forma de declarar la variable lo que hace es decirle al lenguaje que infiera el tipo de dato segun su valor
	fmt.Println(frutas)
}
