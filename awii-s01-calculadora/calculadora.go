package main

import (
	"fmt"
)

func main() {

	fmt.Println("==== CALCULADORA CIENTÍFICA v1.0 ====")

	// Variables para historial
	var historial string
	var contador int = 0

	// Bucle principal
	for {

		var a, b float64
		var operacion string

		// Entrada de datos
		fmt.Print("Ingresa el primer número: ")
		fmt.Scan(&a)

		fmt.Print("Ingresa el segundo número: ")
		fmt.Scan(&b)

		fmt.Print("Ingresa la operación (+, -, *, /, ^, !): ")
		fmt.Scan(&operacion)

		var resultado float64
		var operacionTexto string

		// Switch para operaciones
		switch operacion {

		case "+":
			resultado = a + b
			operacionTexto = fmt.Sprintf("%.2f + %.2f = %.2f", a, b, resultado)

		case "-":
			resultado = a - b
			operacionTexto = fmt.Sprintf("%.2f - %.2f = %.2f", a, b, resultado)

		case "*":
			resultado = a * b
			operacionTexto = fmt.Sprintf("%.2f * %.2f = %.2f", a, b, resultado)

		case "/":
			if b == 0 {
				fmt.Println("Error: no se puede dividir entre cero")
				continue
			}
			resultado = a / b
			operacionTexto = fmt.Sprintf("%.2f / %.2f = %.2f", a, b, resultado)

		case "^":
			// Potencia con for
			resultado = 1
			exponente := int(b)

			for i := 0; i < exponente; i++ {
				resultado *= a
			}

			operacionTexto = fmt.Sprintf("%.2f ^ %d = %.2f", a, exponente, resultado)

		case "!":
			// Factorial
			n := int(a)

			if n < 0 {
				fmt.Println("Error: factorial de número negativo no existe")
				continue
			}

			if n == 0 {
				resultado = 1
			} else {
				resultado = 1
				for i := 1; i <= n; i++ {
					resultado *= float64(i)
				}
			}

			operacionTexto = fmt.Sprintf("%d ! = %.0f", n, resultado)

		default:
			fmt.Println("Error: operación no reconocida")
			continue
		}

		// Mostrar resultado
		fmt.Println("Resultado:", operacionTexto)

		// Guardar historial
		contador++
		historial += fmt.Sprintf("%d) %s\n", contador, operacionTexto)

		// Preguntar si continúa
		var opcion string
		fmt.Print("¿Otra operación? (s/n): ")
		fmt.Scan(&opcion)

		if opcion != "s" {
			break
		}
	}

	// Mostrar historial
	fmt.Println("\n==== HISTORIAL DE OPERACIONES ====")
	fmt.Print(historial)
	fmt.Printf("Total de operaciones realizadas: %d\n", contador)
	fmt.Println("¡Hasta luego!")
}
