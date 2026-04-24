package main

import "fmt"

type Productos struct {
	Nombre   string
	Precio   float64
	Cantidad int
}

func info(p Productos) {
	fmt.Println("Los productos son:", p.Nombre)
	fmt.Println("El precio es:", p.Precio)
	fmt.Println("La cantidad es:", p.Cantidad)
}

func totales(v Productos) float64 {
	return v.Precio * float64(v.Cantidad)
}

func Stock(p Productos) string {
	if p.Cantidad == 0 {
		return "no disponible"
	}
	return "disponible"
}

func mostrarProducto(p Productos) {
	fmt.Println("Nombre:", p.Nombre)
	fmt.Println("Precio:", p.Precio)
	fmt.Println("Cantidad:", p.Cantidad)
	fmt.Println("Total:", totales(p))
	fmt.Println("Estado:", Stock(p))
}

func main() {
	p1 := Productos{"Laptop", 1999.99, 15}
	p2 := Productos{"Mouse", 25.99, 0}
	p3 := Productos{"Teclado", 45.75, 10}
	fmt.Println("\n")
	mostrarProducto(p1)
	fmt.Println("\n")
	mostrarProducto(p2)
	fmt.Println("\n")
	mostrarProducto(p3)
	fmt.Println("\n")
}
