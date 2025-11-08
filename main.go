package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func createDatabase() {
	db, err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var dbname = "aguirre_bogado_galarza_martinez_db1"

	db.Exec(`drop database if exists ` + dbname)

	_, err = db.Exec(`create database ` + dbname)
	if err != nil {
		log.Fatal(err)
	}

}

func createTables(db *sql.DB) {
	sql, err := os.ReadFile("sql/load_tables.sql")
	if err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec(string(sql)); err != nil {
		log.Fatal(err)
	}
}

func createKeys(db *sql.DB) {
	sql, err := os.ReadFile("sql/load_keys.sql")
	if err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec(string(sql)); err != nil {
		log.Fatal(err)
	}
}

func removeKeys(db *sql.DB) {
	sql, err := os.ReadFile("sql/remove_keys.sql")
	if err != nil {
		log.Fatal(err)
	}

	if _, err := db.Exec(string(sql)); err != nil {
		log.Fatal(err)
	}
}

type Cliente struct {
	id_cliente                        int
	nombre, apellido                  string
	dni                               int
	fecha_nacimiento, telefono, email string
}

type Aeropuerto struct {
	id_aeropuerto, nombre, localidad, provincia string
}

type Ruta struct {
	nro_ruta                                              int
	id_aeropuerto_origen, id_aeropuerto_destino, duracion string
}

type Datos_prueba struct {
	id_orden             int
	operacion            string
	nro_ruta             int
	f_salida_vuelo       string
	nro_asientos_totales int
}

func loadData(db *sql.DB) {

	loadClientes(db)
	loadRuta(db)
	loadAeropuertos(db)
	loadDatosPrueba(db)
}

func loadClientes(db *sql.DB) {
	var archivoC = "data/clientes.json"

	var data, err = os.ReadFile(archivoC)
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v", archivoC, err)
	}
	var clientes []Cliente
	err = json.Unmarshal(data, &clientes)

	if err != nil {
		log.Fatalf("JSON nomarshalling failed: %s", err)
	}
	//queda todo le clientes, creo (verificar eso)

	for _, cli := range clientes {
		_, err = db.Exec(`insert into cliente(id_cliente,nombre,apellido,dni,fecha_nacimiento,telefono,email)
		values ($1,$2,$3,$4,$5,$6,$7)`,
			cli.id_cliente, cli.nombre, cli.apellido, cli.dni, cli.fecha_nacimiento, cli.telefono, cli.email)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %s : %s", cli.dni, err)
		}
	}
}

func loadRuta(db *sql.DB) {
	var archivoR = "data/rutas.json"

	var data, err = os.ReadFile(archivoR)
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v", archivoR, err)
	}
	var rutas []Ruta
	err = json.Unmarshal(data, &rutas)

	if err != nil {
		log.Fatalf("JSON nomarshalling failed: %s", err)
	}

	for _, r := range rutas {
		_, err = db.Exec(`insert into ruta(nro_ruta,id_aeropuerto_origen,id_aeropuerto_destino,duracion)
		values($1,$2,$3,$4)`,
			r.nro_ruta, r.id_aeropuerto_origen, r.id_aeropuerto_destino, r.duracion)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %s : %s", r.nro_ruta, err)
		}
	}
}

func loadAeropuertos(db *sql.DB) {
	var archivoA = "data/aeropuertos.json"

	var data, err = os.ReadFile(archivoA)
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v", archivoA, err)
	}
	var aeropuertos []Aeropuerto
	err = json.Unmarshal(data, &aeropuertos)

	if err != nil {
		log.Fatalf("JSON nomarshalling failed: %s", err)
	}

	for _, a := range aeropuertos {
		_, err = db.Exec(`insert into ruta(id_aeropuerto, nombre, localidad, provincia)
		values($1,$2,$3,$4)`, a.id_aeropuerto, a.nombre, a.localidad, a.provincia)
		if err != nil {
			log.Fatalf("ERROR al cargar el aeropuerto %s : %s", a.id_aeropuerto, err)
		}
	}
}

func loadDatosPrueba(db *sql.DB) {
	var archivoD = "data/datos_de_prueba.json"

	var data, err = os.ReadFile(archivoD)
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v", archivoD, err)
	}
	var pruebas []Datos_prueba
	err = json.Unmarshal(data, &pruebas)

	if err != nil {
		log.Fatalf("JSON nomarshalling failed: %s", err)
	}

	for _, p := range pruebas {
		_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales)
		values($1,$2,$3,$4,$5)`, p.id_orden, p.operacion, p.nro_ruta, p.f_salida_vuelo, p.nro_asientos_totales)
		if err != nil {
			log.Fatalf("ERROR al cargar el dato de prueba %s : %s", p.id_orden, err)
		}
	}
}

func main() {
	var opcion int
	var running = true

	var db *sql.DB
	var dbname = "aguirre_bogado_galarza_martinez_db1"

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

	for running {
		fmt.Print("Inserte opcion: ")
		fmt.Scanln(&opcion)
		if opcion == 1 {
			if db != nil {
				db.Close()
			}
			createDatabase()
			fmt.Println(`Base de datos ${dbname} creada.`)
		}

		if db != nil {
			db.Close()
		}

		db, err := sql.Open("postgres", "user=postgres dbname="+dbname+" sslmode=disable")
		if err != nil {
			log.Fatal(err)
		}
		defer db.Close()

		switch opcion {
		case 2:
			createTables(db)
			fmt.Println("Tablas creadas.")
		case 3:
			createKeys(db)
			fmt.Println("Primary keys & Foreign keys creadas.")
		case 4:
			removeKeys(db)
			fmt.Println("Primary keys & Foreign keys eliminadas.")
		case 5:
			loadData(db)
			fmt.Println("Datos JSON cargados.")
		case 0:
			fmt.Println("Saliendo...")
			running = false
		}
	}

}
