package main

import "fmt"

func main() {
	var numero int = 10
	numero2 := 20
	fmt.Println(numero, numero2)

	var numeroEntero = 10
	var numeroDoble = 20.5

	resultado := numeroEntero + int(numeroDoble) // en golang no nos da problemas cuando imprimimos entero (ya que necesitamos es imprimir cadenas) pero si daria problema cuando sumamos un entero con un doble es mas para hacer la suma de un entero tendriamos que hacer cast de doble a entero o de entero a doble para realizar la suma
	fmt.Println(resultado)

	var nombre string = "Amin"
	apellido := "Gonzalez"
	nombreCompleto := nombre + " " + apellido // en golang se concatena con +
	fmt.Println(nombreCompleto)

	var edad int = 35
	var primerNombre, primerApellido, segundoApellido string = "Daniel", "Viera", "Artunduaga"
	var nombresApellidos string = primerNombre + " " + primerApellido + " " + segundoApellido
	fmt.Println(edad)
	fmt.Println(nombresApellidos)
}
