package main

import "fmt"

func main() {
	fmt.Println(" hola calculadora")

	var historial []string
	contador := 0
	var continuar string

	for {
		var a, b int
		var op string

		fmt.Print("Ingresa el primer número: ")
		fmt.Scanln(&a)

		fmt.Print("Ingresa el segundo número: ")
		fmt.Scanln(&b)

		fmt.Print("Ingresa la operación (+, -, *, /, ^, !): ")
		fmt.Scanln(&op)

		var resultadoStr string

		switch op {
		case "+":
			resultadoStr = fmt.Sprintf("%d + %d = %d", a, b, a+b)
		case "-":
			resultadoStr = fmt.Sprintf("%d - %d = %d", a, b, a-b)
		case "*":
			resultadoStr = fmt.Sprintf("%d * %d = %d", a, b, a*b)
		case "/":
			if b == 0 {
				resultadoStr = "Error: división por cero no permitida"
			} else {
				div := float64(a) / float64(b)
				resultadoStr = fmt.Sprintf("%d / %d = %.2f", a, b, div)
			}
		case "^":
			resultado := 1
			for i := 0; i < b; i++ {
				resultado *= a
			}
			resultadoStr = fmt.Sprintf("%d ^ %d = %d", a, b, resultado)
		case "!":
			if a < 0 {
				resultadoStr = "Error: factorial no definido para números negativos"
			} else {
				resultado := 1
				for i := 1; i <= a; i++ {
					resultado *= i
				}
				resultadoStr = fmt.Sprintf("%d! = %d", a, resultado)
			}
		default:
			resultadoStr = "Operación no válida. Usa +, -, *, /, ^, !"
		}

		fmt.Println("Resultado:", resultadoStr)

		historial = append(historial, resultadoStr)
		contador++

		fmt.Print("¿Otra operación? (s/n): ")
		fmt.Scanln(&continuar)

		if continuar == "n" {
			break
		}
	}

	fmt.Println("==== HISTORIAL DE OPERACIONES ====")
	for i, op := range historial {
		fmt.Printf("%d) %s\n", i+1, op)
	}
	fmt.Printf("Total de operaciones realizadas: %d\n", contador)
	fmt.Println("¡Hasta luego!")
}
