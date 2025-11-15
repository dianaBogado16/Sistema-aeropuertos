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

func loadTriggerAndSP(db *sql.DB) {

	var archivoSP = "sql/load_sp.sql"
	sp, err := os.ReadFile(archivoSP)

	if err != nil {
		log.Fatalf("ERROR no se pudo ingresar a los SP : %s", err)
	}

	if _, err := db.Exec(string(sp)); err != nil {
		// log.Fatalf("ERROR no se pudieron cargarlo los SP a la base de datos : %s", err)
		log.Fatal(err)
	}

	var archivoT = "sql/load_triggers.sql"

	trigger, err := os.ReadFile(archivoT)
	if err != nil {
		log.Fatalf("ERROR no se pudo ingresar a los Trigger : %s", err)
	}

	if _, err := db.Exec(string(trigger)); err != nil {
		log.Fatalf("ERROR no se pudieron cargarlo los Triggers a la base de datos : %s", err)
	}

}

type Cliente struct {
	IdCliente       int    `json:"id_cliente"`
	Nombre          string `json:"nombre"`
	Apellido        string `json:"apellido"`
	Dni             int    `json:"dni"`
	FechaNacimiento string `json:"fecha_nacimiento"`
	Telefono        string `json:"telefono"`
	Email           string `json:"email"`
}

type Aeropuerto struct {
	IdAeropuerto string `json:"id_aeropuerto"`
	Nombre       string `json:"nombre"`
	Localidad    string `json:"localidad"`
	Provincia    string `json:"provincia"`
}

type Ruta struct {
	NroRuta             int    `json:"nro_ruta"`
	IdAeropuertoOrigen  string `json:"id_aeropuerto_origen"`
	IdAeropuertoDestino string `json:"id_aeropuerto_destino"`
	Duracion            string `json:"duracion"`
}

type DatosPrueba struct {
	IdOrden            int    `json:"id_orden"`
	Operacion          string `json:"operacion"`
	NroRuta            int    `json:"nro_ruta"`
	FSalidaVuelo       string `json:"f_salida_vuelo"`
	NroAsientosTotales int    `json:"nro_asientos_totales"`
	IdVuelo            int    `json:"id_vuelo"`
	IdCliente          int    `json:"id_cliente"`
	IdReserva          int    `json:"id_reserva"`
	NroAsiento         int    `json:"nro_asiento"`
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
			cli.IdCliente, cli.Nombre, cli.Apellido, cli.Dni, cli.FechaNacimiento, cli.Telefono, cli.Email)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %d : %s", cli.Dni, err)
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
		values($1,$2,$3,$4)`, r.NroRuta, r.IdAeropuertoOrigen, r.IdAeropuertoDestino, r.Duracion)
		if err != nil {
			log.Fatalf("ERROR al cargar las rutas %d : %s", r.NroRuta, err)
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
		values($1,$2,$3,$4)`, a.IdAeropuerto, a.Nombre, a.Localidad, a.Provincia)
		if err != nil {
			log.Fatalf("ERROR al cargar el aeropuerto %s : %s", a.IdAeropuerto, err)
		}
	}
}

func loadDatosPrueba(db *sql.DB) {
	var archivoD = "data/datos_de_prueba.json"

	var data, err = os.ReadFile(archivoD)
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v", archivoD, err)
	}
	var pruebas []DatosPrueba
	err = json.Unmarshal(data, &pruebas)

	if err != nil {
		log.Fatalf("JSON nomarshalling failed: %s", err)
	}

	for _, p := range pruebas {
		switch p.Operacion {
		case "apertura":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.IdOrden, p.Operacion, p.NroRuta, p.FSalidaVuelo, p.NroAsientosTotales, nil, nil, nil, nil)
		case "reserva":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.IdOrden, p.Operacion, nil, nil, nil, p.IdVuelo, p.IdCliente, nil, nil)
		case "check-in":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.IdOrden, p.Operacion, nil, nil, nil, nil, p.IdCliente, p.IdReserva, p.NroAsiento)
		case "anulacion":
			_, err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo,id_cliente,id_reserva,nro_asiento)
			values($1,$2,$3,$4,$5,$6,$7,$8,$9)`, p.IdOrden, p.Operacion, nil, nil, nil, nil, p.IdCliente, p.IdReserva, nil)
		}
		if err != nil {
			log.Fatalf("ERROR al cargar el dato de prueba %d : %s", p.IdOrden, err)
		}
	}
}

func initPruebas(db *sql.DB) {

	//Apertura de vuelo
	rows, err := db.Query(`
		select id_orden, nro_ruta, f_salida_vuelo, nro_asientos_totales
		from datos_de_prueba
		where operacion= 'apertura'
	`)
	if err != nil {
		log.Fatalf("%s", err)
	}

	rows.Close()

	var apertura DatosPrueba

	for rows.Next() {
		if err := rows.Scan(&apertura.IdOrden, &apertura.NroRuta, &apertura.FSalidaVuelo, &apertura.NroAsientosTotales); err != nil {
			log.Fatalf("%s", err)
		}

		//separo fecha y hora del timestamp

		f := apertura.FSalidaVuelo[:10]
		h := apertura.FSalidaVuelo[11:16]

		var idVuelo int

		err = db.QueryRow(
			` select apertura_vuelo($1, $2, $3, $4)`,
			apertura.NroRuta, f, h, apertura.NroAsientosTotales,
		).Scan(&idVuelo)

		if err != nil {
			fmt.Printf("Error al ejecutar la apertura para la orden %d: %v\n", apertura.IdOrden, err)
			continue
		}

		if idVuelo == -1 {
			fmt.Printf("Apertura RECHAZADA para la orden %d: %v\n", apertura.IdOrden, err)
		} else {
			fmt.Printf("Apertura exitosa. Orden %d -> Vuelo %d \n", apertura.IdOrden, idVuelo)
		}

	}
	rows.Close()

	// Reserva
	rows, err = db.Query(`select id_orden,operacion,id_vuelo,id_cliente from datos_de_prueba where operacion = 'reserva'`)
	if err != nil {
		log.Fatalf("%s", err)
	}

	var reserva DatosPrueba
	var dato int = 0
	for rows.Next() {
		dato++
		if err := rows.Scan(&reserva.IdOrden, &reserva.Operacion, &reserva.IdVuelo, &reserva.IdCliente); err != nil {
			log.Fatalf("%s", err)
		}
		var r int
		err = db.QueryRow(`insert into reserva_pasaje(id_reserva,id_vuelo,id_cliente,f_reserva,nro_asiento,f_check_in,estado) values($1,$2,$3,$4,$5,$6,$7) returning id_reserva`, dato, reserva.IdVuelo, reserva.IdCliente, time.Now().Format("2006/01/02 15:04"), nil, nil, nil).Scan(&r)

		if err != nil {
			fmt.Println("-1 , no se ha cargado la orden con el ID_orden:", reserva.IdOrden, err)
		} else {
			fmt.Println("Reserva creada existosamente, numero de reserva: ", r)
		}

	}
	rows.Close()

	// Check-In
	rows, err = db.Query(`select id_orden, operacion, id_cliente, id_reserva, nro_asiento from datos_de_prueba where operacion = 'check-in'`)
	if err != nil {
		log.Fatal(err)
	}

	var checkIn DatosPrueba

	for rows.Next() {
		if err = rows.Scan(&checkIn.IdOrden, &checkIn.Operacion, &checkIn.IdCliente, &checkIn.IdReserva, &checkIn.NroAsiento); err != nil {
			log.Fatal(err)
		}
		var exito bool
		err := db.QueryRow(`select check_in_asiento($1, $2, $3)`, checkIn.IdReserva, checkIn.IdCliente, checkIn.NroAsiento).Scan(&exito)
		if err != nil {
			fmt.Printf("Error al cargar el check-in para la orden %d: %v\n", checkIn.IdOrden, err)
		}
		if exito {
			fmt.Printf("Check-in para la orden %d (Reserva: %d) se realizo con exito.\n", checkIn.IdOrden, checkIn.IdReserva)
		}
	}
	rows.Close()
}

func main() {

	var opcion int
	var running = true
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
			createDatabase()
			fmt.Println("Base de datos " + dbname + " creada.")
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
			loadTriggerAndSP(db)
			fmt.Println("Stored procedures y triggers cargados.")
		case 7:
			initPruebas(db)

		case 0:
			fmt.Println("Saliendo...")
			running = false
		}
		opcion = 0
	}
}
