package main

// asi se puede importar multiples paquetes, lo bueno de go es que te dice que paquetes no estas usando, al no usarlos dara error
import (
	"fmt"
	"os"
)

func main() {
	envVar := os.Getenv("HOME") // con el paquete os y el metodo getenv podemos tomar la variable de entorno
	if envVar == "" {
		fmt.Println("HOME environmet variable is not set")
	} else {
		fmt.Printf("HOME environment variable: %s\n", envVar) // con printf podemos imprimir una variable con un formatio con %s para que tome la variable en el texto correspondiente
	}

	file, err := os.Create("example.txt")
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer file.Close() // con esto cerramos el stream de creacion de archivos
}
