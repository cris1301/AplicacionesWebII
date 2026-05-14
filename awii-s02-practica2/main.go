package main

import (
	"fmt"
)

type Cliente struct {
	ID      int
	Nombre  string
	Carrera string
	Saldo   float64
}

type Producto struct {
	Id        int
	Nombre    string
	Precio    float64
	Stock     int
	Categoria string
}

type Pedido struct {
	Id         int
	ClienteID  int
	ProductoID int
	Cantidad   int
	Total      float64
	Fecha      string
}

func ListarClientes(clientes []Cliente) {
	fmt.Println("\n=== Clientes Registrados ===")
	if len(clientes) == 0 {
		fmt.Println("No hay clientes registrados.")
		return
	}
	for _, cliente := range clientes {
		fmt.Printf("ID: %d, Nombre: %s, Carrera: %s, Saldo: %.2f\n", cliente.ID, cliente.Nombre, cliente.Carrera, cliente.Saldo)
	}
}
func ListarProductos(productos []Producto) {
	fmt.Println("\n=== Productos Disponibles ===")
	if len(productos) == 0 {
		fmt.Println("No hay productos disponibles.")
		return
	}
	for _, producto := range productos {
		fmt.Printf("ID: %d, Nombre: %s, Precio: %.2f, Stock: %d, Categoria: %s\n", producto.Id, producto.Nombre, producto.Precio, producto.Stock, producto.Categoria)
	}
}
func main() {
	clientes := []Cliente{
		{ID: 1, Nombre: "Juan Perez", Carrera: "Ingeniería en Sistemas", Saldo: 1000.00},
		{ID: 2, Nombre: "Maria Gomez", Carrera: "Administración de Empresas", Saldo: 1500.00},
		{ID: 3, Nombre: "Carlos Sanchez", Carrera: "Derecho", Saldo: 800.00},
	}

	productos := []Producto{
		{Id: 1, Nombre: "Café", Precio: 3.00, Stock: 10, Categoria: "Bebidas"},
		{Id: 2, Nombre: "Latte", Precio: 3.50, Stock: 20, Categoria: "Bebidas"},
		{Id: 3, Nombre: "Americano", Precio: 4.00, Stock: 15, Categoria: "Bebidas"},
		{Id: 4, Nombre: "Café con leche", Precio: 4.50, Stock: 25, Categoria: "Bebidas"},
	}

	ListarClientes(clientes)
	ListarProductos(productos)
}
