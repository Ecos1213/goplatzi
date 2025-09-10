package main

import (
	"fmt"
	"time"
)

func main() {
	i := 2
	fmt.Println("Escribe ", i, " como") // en el println puedes usar el simbolo , para concatenar

	switch i {
	case 1:
		fmt.Println("Uno")
	case 2:
		fmt.Println("Dos")
	case 3:
		fmt.Println("Tres")
	}

	switch time.Now().Weekday() { // la clase time trae metodos Now que es el tiempo de ahora y con weekday traemos el dia de la semana si es martes o miercoles o asi
	case time.Saturday, time.Sunday: // es bueno usar time saturday y time sunday por que lo que hace es decirle que si es uno de estos dias de la seman haga el caso (esto es debido a que si lo colocamos en español y esta otro idioma no pasaria)
		fmt.Println("A descansar!!!")
	default:
		fmt.Println("Toca grabar mas cursos en platzi")
	}

	switch time.Now().Weekday() {
	case time.Tuesday:
		fmt.Println("Lunes")
	case time.Monday:
		fmt.Println("Martes")
	case time.Wednesday:
		fmt.Println("Miercoles")
	case time.Thursday:
		fmt.Println("Jueves")
	case time.Friday:
		fmt.Println("Viernes")
	case time.Saturday:
		fmt.Println("Sabado")
	case time.Sunday:
		fmt.Println("Domingo")
	}

	tiempo := time.Now()
	fmt.Println("La hora es", tiempo)

	switch {
	case tiempo.Hour() < 12:
		fmt.Println("Debes decir buenos dias")
	default:
		fmt.Println("Debes decir buenas tardes")
	}

}
