package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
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
	Id_cliente   		int
	Nombre 				string
	Apellido        	string
	Dni             	int
	Fecha_nacimiento	string
	Telefono			string
	Email 				string
}

type Aeropuerto struct {
	Id_Aeropuerto	string
	Nombre 	  		string
	Localidad 		string
	Provincia 		string
}

type Ruta struct {
	Nro_Ruta                 int
	Id_Aeropuerto_Origen	string
	Id_Aeropuerto_Destino	string
	Duracion 				string
}

type Datos_prueba struct {
	// Respeten las convenciones
	// Go: FSalidaVuelo
	// sql: f_salida_vuelo
	Id_Orden       			int       `json:"id_orden"`
	Operacion   			string    `json:"operacion"`
	Nro_Ruta      			int       `json:"nro_ruta"`
	F_Salida_Vuelo    		string 	  `json:"f_salida_vuelo"`
	Nro_Asientos_Totales 	int       `json:"nro_asientos_totales"`
	Id_Vuelo       			int       `json:"id_vuelo"`
	Id_Cliente       		int       `json:"id_cliente"`
	Id_Reserva    			int       `json:"id_reserva"`
	Nro_Asiento    			int       `json:"nro_asiento"`
	
}

func loadData(db *sql.DB) {
	loadClientes(db)
	loadAeropuertos(db)
	loadRuta(db)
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

	for _, cli := range clientes {
		_, err = db.Exec(`insert into cliente(id_cliente,nombre,apellido,dni,fecha_nacimiento,telefono,email)
		values ($1,$2,$3,$4,$5,$6,$7)`,
			cli.Id_cliente, cli.Nombre, cli.Apellido, cli.Dni, cli.Fecha_nacimiento, cli.Telefono, cli.Email)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %s : %s", cli.Dni, err)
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
		values($1,$2,$3,$4)`, r.Nro_Ruta, r.Id_Aeropuerto_Origen, r.Id_Aeropuerto_Destino, r.Duracion)
		if err != nil {
			log.Fatalf("ERROR al cargar las rutas %s : %s", r.Nro_Ruta, err)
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
		_, err = db.Exec(`insert into aeropuerto(id_aeropuerto, nombre, localidad, provincia)
		values($1,$2,$3,$4)`, a.Id_Aeropuerto, a.Nombre, a.Localidad, a.Provincia)
		if err != nil {
			log.Fatalf("ERROR al cargar el aeropuerto %s : %s", a.Id_Aeropuerto, err)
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
		switch p.Operacion{
		case "apertura":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.Id_Orden, p.Operacion, p.Nro_Ruta, p.F_Salida_Vuelo, p.Nro_Asientos_Totales,nil,nil,nil,nil)
		case "reserva":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.Id_Orden, p.Operacion, nil, nil, nil,p.Id_Vuelo,p.Id_Cliente,nil,nil)
		case "check-in":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.Id_Orden, p.Operacion, nil, nil, nil,nil,p.Id_Cliente,p.Id_Reserva,p.Nro_Asiento)
		case "anulacion":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.Id_Orden, p.Operacion, nil, nil, nil,nil,p.Id_Cliente,p.Id_Reserva,nil,)
		}
		if err != nil {
			log.Fatalf("ERROR al cargar el dato de prueba %d : %s", p.Id_Orden, err)
		}
	}
}

func initPruebas(db *sql.DB){

	//DATOS DE PRUEBA POR LA FALTA DE APERTURA
	//sin asientos
	var _, err = db.Exec(`insert into vuelo values($1,$2,$3,$4,$5)`,1,5050,"2025-11-30","15:00",170)
	if err != nil {
		log.Fatalf("ERROR al cargar la prueba del vuelo %d : %s", 1, err)
	}
	//con asientos 2
	_, err = db.Exec(`insert into vuelo values($1,$2,$3,$4,$5)`,2,5050,"2025-11-30","15:00",2)
	if err != nil {
		log.Fatalf("ERROR al cargar la prueba del vuelo %d : %s", 2, err)
	}
	
	var rows , erro = db.Query(`select id_orden,operacion,id_vuelo,id_cliente from datos_de_prueba where operacion = 'reserva'`)
	if erro != nil{
		log.Fatalf("%s",erro)
	}
	var reserva Datos_prueba
	var dato int = 0
	for rows.Next(){
		dato++
		if err := rows.Scan(&reserva.Id_Orden, &reserva.Operacion,&reserva.Id_Vuelo,&reserva.Id_Cliente); err !=nil{
			log.Fatalf("%s",err)
			}
			fmt.Println(reserva.Id_Orden, reserva.Operacion,reserva.Id_Vuelo,reserva.Id_Cliente)
			var id_r int
			err = db.QueryRow(`insert into reserva_pasaje(id_reserva,id_vuelo,id_cliente,f_reserva,nro_asiento,f_check_in,estado) values($1,$2,$3,$4,$5,$6,$7) returning id_reserva`,dato,reserva.Id_Vuelo,reserva.Id_Cliente,time.Now().Format("2006/01/02 15:04"),nil,nil,nil,).Scan(&id_r)
			fmt.Println(id_r)
			
			if err != nil {
				fmt.Println("-1 , no se a carga la orden con el ID: %d , %s",reserva.Id_Orden, err)
			} else {
				fmt.Println("Reserva creada existosamente, numero de reserva: %d", id_r)
			}
			
			
	}

}

func main() {
	
	var opcion int
	var running = true

	var db *sql.DB
	var dbname = "aguirre_bogado_galarza_martinez_db1"

	fmt.Println("\033[36m##\033[0m \033[33mMenú\033[0m \033[36m##\033[0m")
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
			fmt.Println("Base de datos "+dbname+" creada.")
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
		case 6:
			initPruebas(db)
			
		case 0:
			fmt.Println("Saliendo...")
			running = false
		}
		opcion = 0
	}
}
