package main

import "fmt"

func main() {
	var arreglo [5]int                         // asi se delcara un arreglo en golang, le decimos que son 5 enteros en este caso
	fmt.Println("Arreglo completo: ", arreglo) // como no esta definido lo que mostrara el arreglo es 0 ya que golang lo que hace a las variables que no son definidas le coloca un valor estandar por defecto segun su tipo

	arreglo[4] = 100 // definimos el valor de un arreglo como php
	fmt.Println("Arreglo completo: ", arreglo)
	fmt.Println("Elemento en la posicion 4: ", arreglo[4]) // podemos mostrar el arreglo de cierta posicion asi como en php

	fmt.Println("Tamaño del arreglo: ", len(arreglo))    // con el metodo len podemos tomar la longitud del arreglo
	fmt.Println("Capacidad del arreglo: ", cap(arreglo)) // con el metodo cap podemos tomar la capacidad total que tiene el arreglo para almacenar

	// una forma mas tradicional de asignar valores y definir variables en go
	lista := [5]int{1, 2, 3, 4, 5}
	fmt.Println("original: ", lista)

	/*

		En Go, un array tiene las siguientes propiedades:

		Len (Longitud): Indica cuántos elementos tiene el array. Se obtiene usando len(array).
		Capacity (Capacidad): Es la cantidad máxima de elementos que puede almacenar el array sin necesidad de redimensionar. Para los arrays estáticos, la capacidad es igual a la longitud.
		Valores: Son los elementos almacenados en el array, que pueden ser de un tipo específico definido al momento de declararlo (por ejemplo, int, string, etc.).
		Conocer estos conceptos es crucial para manejar la memoria de manera eficiente, optimizar el rendimiento y evitar errores relacionados con el acceso a datos fuera de los límites del array.
	*/

	lista2 := [...]int{1, 2, 3, 4, 5, 6} // si queremos que golang coloque el limite del array y no el usuario podemos colocar en el simbolo el array ... para que golang inhera el limite
	fmt.Println("inferido: ", lista2)
	fmt.Println("Tamaño del arreglo inferido: ", len(lista2))
}
