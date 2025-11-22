package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	_ "github.com/lib/pq"
	bolt "go.etcd.io/bbolt"
)

func createDatabase() {
	db, err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	dbname := "aguirre_bogado_galarza_martinez_db1"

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
	archivoSP := "sql/load_sp.sql"
	sp, err := os.ReadFile(archivoSP)
	if err != nil {
		log.Fatalf("ERROR no se pudo ingresar a los SP : %s", err)
	}

	if _, err := db.Exec(string(sp)); err != nil {
		// log.Fatalf("ERROR no se pudieron cargarlo los SP a la base de datos : %s", err)
		log.Fatal(err)
	}

	archivoT := "sql/load_triggers.sql"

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

type Vuelo struct {
	IdVuelo                int    `json:"id_vuelo"`
	NroRuta                int    `json:"nro_ruta"`
	FechaSalida            string `json:"fecha_salida"`
	HoraSalida             string `json:"hora_salida"`
	NroAsientosTotales     int    `json:"nro_asientos_totales"`
	NroAsientosDisponibles int    `json:"nro_asientos_disponibles"`
}

type Reserva struct {
	IdReserva            int   		`json:"id_reserva"`
	IdVuelo              int   	 	`json:"id_vuelo"`
	IdCliente            int    	`json:"id_cliente"`
	FechaReserva         string 	`json:"id_fecha_reserva"`
	NroAsiento         	 int 		`json:"nro_asiento"`
	FechaCheckIn         string 	`json:"fecha_check_in"`
	Estado         		 string		`json:"estado"`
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

type Fila struct {
	idOrden            int
	operacion          string
	nroRuta            sql.NullInt64
	fSalidaVuelo       sql.NullString
	nroAsientosTotales sql.NullInt64
	idVuelo            sql.NullInt64
	idCliente          sql.NullInt64
	idReserva          sql.NullInt64
	nroAsiento         sql.NullInt64
}

func loadData(db *sql.DB) {
	loadClientes(db)
	loadAeropuertos(db)
	loadRuta(db)
	loadDatosPrueba(db)
}

func loadClientes(db *sql.DB) {
	archivoC := "data/clientes.json"

	data, err := os.ReadFile(archivoC)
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
	archivoR := "data/rutas.json"

	data, err := os.ReadFile(archivoR)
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
	archivoA := "data/aeropuertos.json"

	data, err := os.ReadFile(archivoA)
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
	archivoD := "data/datos_de_prueba.json"

	data, err := os.ReadFile(archivoD)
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
	rows, err := db.Query(`select id_orden, operacion, nro_ruta, f_salida_vuelo, nro_asientos_totales, id_vuelo, id_cliente, id_reserva, nro_asiento from datos_de_prueba order by id_orden`)
	if err != nil {
		log.Fatalf("%s", err)
	}
	defer rows.Close()

	for rows.Next() {
		var datos Fila
		if err := rows.Scan(&datos.idOrden, &datos.operacion, &datos.nroRuta, &datos.fSalidaVuelo, &datos.nroAsientosTotales, &datos.idVuelo, &datos.idCliente, &datos.idReserva, &datos.nroAsiento); err != nil {
			log.Fatalf("Error al escanear los datos de prueba: %s", err)
		}

		operacion := strings.TrimSpace(datos.operacion)

		switch operacion {
		case "apertura":
			procesarOrdenApertura(db, datos)
		case "reserva":
			procesarOrdenReserva(db, datos)
		case "check-in":
			procesarOrdenCheckIn(db, datos)
		case "anulacion":
			procesarOrdenAnulacion(db, datos)
		}
	}
}

func procesarOrdenApertura(db *sql.DB, datos Fila) {
	f := datos.fSalidaVuelo.String[:10]
	h := datos.fSalidaVuelo.String[11:16]

	var idVuelo int

	err := db.QueryRow(`select apertura_vuelo($1, $2, $3, $4)`, datos.nroRuta, f, h, datos.nroAsientosTotales).Scan(&idVuelo)
	if err != nil {
		fmt.Printf("[APERTURA] Error al ejecutar la apertura para la orden %d\n", datos.idOrden)
	}

	if idVuelo == -1 {
		fmt.Printf("[APERTURA] Rechazada para la orden %d.\n", datos.idOrden)
	} else {
		fmt.Printf("[APERTURA] Orden %d: Apertura de vuelo con id %d se realizo con exito.\n", datos.idOrden, idVuelo)
	}
}

func procesarOrdenReserva(db *sql.DB, datos Fila) {
	var idRe int
	err := db.QueryRow(`select ingreso_reservas($1,$2,$3)`, datos.idVuelo, datos.idCliente, time.Now().Format("2006/01/02 15:04")).Scan(&idRe)
	if err != nil {
		fmt.Println("[RESERVA] -1, no se ha cargado la orden con el ID_orden:", datos.idOrden)
	}

	if idRe == -1 {
		fmt.Println("[RESERVA] -1, no se ha cargado la orden con el ID_orden:", datos.idOrden)
	} else {
		fmt.Println("[RESERVA] Creada existosamente, numero de reserva: ", idRe)
	}
}

func procesarOrdenCheckIn(db *sql.DB, datos Fila) {
	var exito bool
	err := db.QueryRow(`select check_in_asiento($1, $2, $3)`, datos.idReserva, datos.idCliente, datos.nroAsiento).Scan(&exito)
	if err != nil {
		fmt.Printf("[CHECK-IN] Error al cargar el check-in para la orden %d. [ERROR] %v\n", datos.idOrden, err)
	}
	if exito {
		fmt.Printf("[CHECK-IN] Orden %d: Check-in %d se realizo con exito.\n", datos.idOrden, datos.idReserva.Int64)
	}
}

func procesarOrdenAnulacion(db *sql.DB, datos Fila) {
	var exito bool
	err := db.QueryRow(`select anulacion_reserva($1, $2)`, datos.idReserva, datos.idCliente).Scan(&exito)
	if err != nil {
		fmt.Printf("[ANULACIÓN] Error al cargar la anulación para la orden %d. [ERROR] %v\n", datos.idOrden, err)
	}
	if exito {
		fmt.Printf("[ANULACIÓN] Orden %d: Anulación de reserva %d se realizo con exito.\n", datos.idOrden, datos.idReserva.Int64)
	}
}

// Falta funciones para cargar datos de 'cliente', 'vuelo', 'reserva' en la db de bolt
func loadBolt(dbname string) {
	archivo := dbname + ".db"

	db, err := bolt.Open(archivo, 0o600, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	loadBoltData(db)
}

func loadBoltData(db *bolt.DB) {
	loadBoltClientes(db)
	loadBoltRutas(db)
	loadBoltAeropuerto(db)
	loadBoltVuelos(db)
	loadBoltReservas(db)
}

func loadBoltClientes(db *bolt.DB) {
	archivo := "data/clientes.json"
	data, err := os.ReadFile(archivo)
	if err != nil {
		log.Fatal(err)
	}

	var clientes []Cliente
	err = json.Unmarshal(data, &clientes)
	if err != nil {
		log.Fatal(err)
	}

	for _, cliente := range clientes {
		key := []byte(strconv.Itoa(cliente.IdCliente))
		value, err := json.Marshal(cliente)
		if err != nil {
			log.Fatal(err)
		}

		CreateUpdate(db, "cliente", key, value)
	}

	fmt.Printf("Clientes creades:\n")
	
	resultado, err := ReadUnique(db, "cliente", []byte(strconv.Itoa(1)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)

	
	resultado, err = ReadUnique(db, "cliente", []byte(strconv.Itoa(2)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)	
	
	resultado, err = ReadUnique(db, "cliente", []byte(strconv.Itoa(3)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)
	
	fmt.Printf("...\n")
	fmt.Printf("Clientes agregades a BoltDB.\n")
	fmt.Printf("  					\n")
}

func loadBoltVuelos(db *bolt.DB) {
	vuelo1 := Vuelo{1, 5050, "2025-11-30", "14:00:00", 170, 168}
	vuelo2 := Vuelo{2, 5051, "2025-11-31", "15:00:00", 160, 158}
	vuelo3 := Vuelo{3, 5052, "2025-12-01", "16:00:00", 165, 163}

	data, err := json.Marshal(vuelo1)
	if err != nil {
		log.Fatal(err)
	}
	CreateUpdate(db, "vuelo", []byte(strconv.Itoa(vuelo1.IdVuelo)), data)

	data, err = json.Marshal(vuelo2)
	if err != nil {
		log.Fatal(err)
	}
	CreateUpdate(db, "vuelo", []byte(strconv.Itoa(vuelo2.IdVuelo)), data)

	data, err = json.Marshal(vuelo3)
	if err != nil {
		log.Fatal(err)
	}
	CreateUpdate(db, "vuelo", []byte(strconv.Itoa(vuelo3.IdVuelo)), data)
	
	fmt.Printf("Vuelos creados:\n")

	resultado, err := ReadUnique(db, "vuelo", []byte(strconv.Itoa(vuelo1.IdVuelo)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)

	resultado, err = ReadUnique(db, "vuelo", []byte(strconv.Itoa(vuelo2.IdVuelo)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)

	resultado, err = ReadUnique(db, "vuelo", []byte(strconv.Itoa(vuelo3.IdVuelo)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)
	
	fmt.Printf("...\n")	
	fmt.Printf("Vuelos agregados a BoltDB.\n")
	fmt.Printf("  					\n")
}

func loadBoltRutas(db *bolt.DB) {
	archivo := "data/rutas.json"
	data, err := os.ReadFile(archivo)
	if err != nil {
		log.Fatal(err)
	}

	var rutas []Ruta
	err = json.Unmarshal(data, &rutas)
	if err != nil {
		log.Fatal(err)
	}

	for _, ruta := range rutas {
		key := []byte(strconv.Itoa(ruta.NroRuta))
		value, err := json.Marshal(ruta)
		if err != nil {
			log.Fatal(err)
		}

		CreateUpdate(db, "ruta", key, value)
	}
	
	fmt.Printf("Rutas creadas:\n")
	
	resultado, err := ReadUnique(db, "ruta", []byte(strconv.Itoa(5050)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)

	resultado, err = ReadUnique(db, "ruta", []byte(strconv.Itoa(5051)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)	
	
	resultado, err = ReadUnique(db, "ruta", []byte(strconv.Itoa(5100)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)
	
	fmt.Printf("...\n")
	fmt.Printf("Rutas agregadas a BoltDB.\n")
	fmt.Printf("  					\n")
}

func loadBoltAeropuerto(db *bolt.DB) error {
	aero := []byte("aeropuerto")

	dbPG, err := sql.Open("postgres", "user=postgres host=localhost dbname=aguirre_bogado_galarza_martinez_db1 sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}

	rows, err := dbPG.Query(`select * from aeropuerto`)
	if err != nil {
		log.Fatalf("%s", err)
	}
	defer rows.Close()

	tx, err := db.Begin(true)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	bucket, err := tx.CreateBucketIfNotExists(aero)
	if err != nil {
		return err
	}

	for rows.Next() {
		var a Aeropuerto
		erro := rows.Scan(&a.IdAeropuerto, &a.Nombre, &a.Localidad, &a.Provincia)

		key := []byte(a.IdAeropuerto)

		value, erro := json.Marshal(a)
		if erro != nil {
			return erro
		}

		erro = bucket.Put(key, value)
		if erro != nil {
			return erro
		}

	}

	if err := tx.Commit(); err != nil {
		return err
	}
	printBucketAeropuerto(db)
	return nil
}

func loadBoltReservas(db *bolt.DB) {
	reserva1 := Reserva{1, 1, 4, "2025-12-01", 63, "2025-12-03","reservado"}
	reserva2 := Reserva{2, 2, 5, "2025-12-13", 85, "2025-12-14" ,"reservado"}
	reserva3 := Reserva{3, 4, 1, "2025-12-24", 12, "2025-12-25" ,"confirmado"}
	reserva4 := Reserva{4, 3, 2, "2025-12-25", 34, "2025-12-27" ,"confirmado"}
	reserva5 := Reserva{5, 5, 6, "2025-12-31", 46, "2025-12-31" ,"confirmado"}

	data, err := json.Marshal(reserva1)
	if err != nil {
		log.Fatal(err)
	}
	CreateUpdate(db, "reserva", []byte(strconv.Itoa(reserva1.IdReserva)), data)

	data, err = json.Marshal(reserva2)
	if err != nil {
		log.Fatal(err)
	}
	
	CreateUpdate(db, "reserva", []byte(strconv.Itoa(reserva2.IdReserva)), data)
	
	
	data, err = json.Marshal(reserva3)
	if err != nil {
		log.Fatal(err)
	}
	CreateUpdate(db, "reserva", []byte(strconv.Itoa(reserva3.IdReserva)), data)
	
	
	data, err = json.Marshal(reserva4)
	if err != nil {
		log.Fatal(err)
	}
	CreateUpdate(db, "reserva", []byte(strconv.Itoa(reserva4.IdReserva)), data)
	
	
	data, err = json.Marshal(reserva5)
	if err != nil {
		log.Fatal(err)
	}
	CreateUpdate(db, "reserva", []byte(strconv.Itoa(reserva5.IdReserva)), data)

	
	fmt.Printf("Reservas creadas:\n")
	fmt.Printf("  					\n")
	fmt.Printf("Reservados: \n")

	resultado, err := ReadUnique(db, "reserva", []byte(strconv.Itoa(reserva1.IdReserva)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)

	resultado, err = ReadUnique(db, "reserva", []byte(strconv.Itoa(reserva2.IdReserva)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)
	
	fmt.Printf("  					\n")
	fmt.Printf("Confirmados: \n")
	
	resultado, err = ReadUnique(db, "reserva", []byte(strconv.Itoa(reserva3.IdReserva)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)
	
	resultado, err = ReadUnique(db, "reserva", []byte(strconv.Itoa(reserva4.IdReserva)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)
	
	resultado, err = ReadUnique(db, "reserva", []byte(strconv.Itoa(reserva5.IdReserva)))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s\n", resultado)

	fmt.Printf("...\n")	
	fmt.Printf("Reservas agregadas a BoltDB.\n")
	fmt.Printf("  					\n")
}


func CreateUpdate(db *bolt.DB, bucketName string, key []byte, value []byte) error {
	tx, err := db.Begin(true)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	bucket, _ := tx.CreateBucketIfNotExists([]byte(bucketName))
	err = bucket.Put(key, value)
	if err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func ReadUnique(db *bolt.DB, bucketName string, key []byte) ([]byte, error) {
	var buf []byte

	err := db.View(func(tx *bolt.Tx) error {
		bucket := tx.Bucket([]byte(bucketName))
		buf = bucket.Get(key)
		return nil
	})

	return buf, err
}

func printBucketAeropuerto(db *bolt.DB) {
	log.SetFlags(0) // para que no sean las fechas en cada uno de los aeropuertos
	db.View(func(tx *bolt.Tx) error {
		b := tx.Bucket([]byte("aeropuerto"))
		if b == nil {
			log.Println("Bucket no encontrado")
			return nil
		}
		log.Println("Aeropuertos Guardos")
		err := b.ForEach(func(_, v []byte) error {
			log.Printf("%s\n", v)
			return nil
		})
		log.Println("...\n Aeropuertos Agregados a BoltDB")
		return err
	})
}

func main() {
	var opcion int
	running := true
	dbname := "aguirre_bogado_galarza_martinez_db1"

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

		db, err := sql.Open("postgres", "user=postgres host=localhost dbname="+dbname+" sslmode=disable")
		if err != nil {
			log.Fatal(err)
		}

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
		case 8:
			loadBolt(dbname)
			running = false
		case 0:
			fmt.Println("Saliendo...")
			running = false
		}
		db.Close()
		opcion = 0
	}
}
