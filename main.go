package main

import(
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"log"
)

func createDatabase() {
	db,err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	_, err = db.Exec(`drop database aguirre_bogado_galarza_martinez_bd1`)
	if err != nil {
			log.Fatal(err)
	}
	
	_, err = db.Exec(`create database aguirre_bogado_galarza_martinez_bd1`)
	if err != nil {
			log.Fatal(err)
	}
	
	fmt.Println("Base de datos creada!")
}

func main() {
	var opcion int
	fmt.Println("## Menú ##")
	fmt.Println("Elegí una opción: ")
	fmt.Println("1  Crear base de datos")
	fmt.Println("2  Crear tablas")
	fmt.Println("3  Agregar PKs y FKs")
	fmt.Println("4  Eliminar PKs y FKs")
	fmt.Println("5  Cargar datos")
	fmt.Println("6  Crear stored procedures y triggers")
	fmt.Println("7  Iniciar pruebas")
	fmt.Println("8  Cargar datos en BoltDB")
	fmt.Println("0  Salir")
	fmt.Scanln(&opcion)
	
	if opcion == 1 {
		createDatabase()
	}
	

}
