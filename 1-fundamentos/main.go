package main

import "fmt"

/*
	func main() {
		fmt.Println("hola go")
	}
*/
/*
func main() {
	var nombre string = "mati"
	var edad int = 21

	fmt.Println(nombre, edad)
}
*/
/*
//el := remplaza el var ... tipo = valor
func main() {
	nombre := "mati"
	edad := 21
	fmt.Println(nombre, edad)
}*/
/*
func main() {
	var contador int
	// Declara "contador" de tipo int, sin asignarle valor explícito.
	// Go le pone automáticamente el "zero value" de int, que es 0.

	var mensaje string
	// Declara "mensaje" de tipo string, sin valor explícito.
	// El zero value de string es "" (string vacío, sin caracteres).

	var listo bool
	// Declara "listo" de tipo bool, sin valor explícito.
	// El zero value de bool es false.

	fmt.Println(contador, mensaje, listo)
	// Imprime los tres valores. Como "mensaje" es un string vacío,
	// se ve como un espacio "de más" entre 0 y false: "0  false"
	// (en realidad ahí está el string vacío, solo que no se ve nada).
}
*/
/*
func main() {
	edad := -10

	if edad < 0 {
		fmt.Println("edad es menor a 0")
	} else if edad < 18 {
		fmt.Println("menor de edad ")
	} else {
		fmt.Println("mayor de edad")
	}
}
*/
func main() {
	rol := "admin"

	switch rol {
	case "admin":
		fmt.Println("acceso total")
		//no hce falta poner "break" en GO cada case termina solo automaticamente a diferencia de js,
		//no hay fallthrough por defecto
	case "user":
		fmt.Println("acceso limitado")
	default:
		fmt.Println("sin rol asignado")
	}
}
