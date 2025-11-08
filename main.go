package main

import(
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"log"
	"encoding/json"
	"os"
	"time"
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

type Cliente struct {
	id_cliente int
	nombre, apellido string
	dni int
	f_nacimiento time.Time
	telefono, email string
	}
	
type Aeropuerto struct {
	id_aeropuerto, nombre ,localidad ,provincia string
	}
	
type Ruta struct {
	nro_ruta int
	id_aeropuerto, id_aeropuerto_destino string
	duracion time.Time
	}
	
type Datos_prueba struct {
	id_orden int
	operacion string
	nro_ruta int
	f_salida_vuelo time.Time
	nro_asientos_totales int
	}

func LoadData(){
	LoadClientes()
	LoadRuta()
	LoadAeropuerto()
	//LoadDatosPrueba()   tengo que arregla algunas cosas de la carga (verificacion de datos)
 	}
	
func LoadClientes{
	archivoC = "clientes.json"
	 
	data, err = os.ReadFile(archivoC);
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v",archivoC,err)
		}
	var clientes []Cliente
	err = json.Unmarshal(data,&clientes)
	
	if err != nil{
		log.Fatalf("JSON nomarshalling failed: %s",err)
		}
	//queda todo le clientes, creo (verificar eso)
	
	db,err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	for _ , cli := range clientes{
		_ ,err = db.Exec(`insert into cliente(id_cliente,nombre,apellido,dni,f_nacimiento,telefono,email) 
		values ($1,$2,$3,$4,$5,$6,$7)`,
		cli.id_cliente,cli.nombre,cli.apellido,cli.dni,cli.f_nacimiento,cli.telefono,cli.email)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %s : %s",cli.dni,err);
			}
		}
}
	

func LoadRuta(){
	archivoR = "rutas.json"
	 
	data, err = os.ReadFile(archivoR);
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v",archivoR,err)
		}
	var aeropuertos []Aeropuerto
	err = json.Unmarshal(data,&aeropuertos)
	
	if err != nil{
		log.Fatalf("JSON nomarshalling failed: %s",err)
		}
	//queda todo en rutas, creo (verificar eso)
	
	db,err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	for _ , r := range rutas{
		_ ,err = db.Exec(`insert into aeropuerto(nro_ruta,id_aeropuerto_origen,id_aeropuerto_destino,duracion) 
		values($1,$2,$3,$4)`,r.nro_ruta,r.id_aeropuerto_origen,r.id_aeropuerto_destino,r.duracion)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %s : %s",r.nro_ruta,err);
			}
		}
} 	

func LoadAeropuertos(){
	archivoA = "aeropuertos.json"
	 
	data, err = os.ReadFile(archivoA);
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v",archivoA,err)
		}
	var aeropuertos []Aeropuerto
	err = json.Unmarshal(data,&aeropuertos)
	
	if err != nil{
		log.Fatalf("JSON nomarshalling failed: %s",err)
		}
	//queda todo en rutas, creo (verificar eso)
	
	db,err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	for _ , a := range aeropuertos{
		_ ,err = db.Exec(`insert into ruta(id_aeropuerto, nombre ,localidad ,provincia) 
		values($1,$2,$3,$4)`,a.id_aeropuerto, a.nombre ,a.localidad ,a.provincia)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %s : %s",a.id_aeropuerto,err);
			}
		}
}

func LoadDatosPrueba(){
		archivoD = "datos_de_prueba.json"
	 
	data, err = os.ReadFile(archivoD);
	if err != nil {
		log.Fatalf("No se encontro el archivo %s : %v",archivoD,err)
		}
	var DatosP []Datos_prueba
	err = json.Unmarshal(data,&DatosP)
	
	if err != nil{
		log.Fatalf("JSON nomarshalling failed: %s",err)
		}
	
	db,err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	for _ , dp := range DatosP{
		_ ,err = db.Exec(`insert into datos_de_prueba(id_orden,operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales) 
		values($1,$2,$3,$4,$5)`,db.id_orden,db.operacion,db.nro_ruta,db.f_salida_vuelo,db.nro_asientos_totales)
		if err != nil {
			log.Fatalf("ERROR al cargar el cliente %s : %s",a.id_aeropuerto,err);
			}
		}
}

func AddPkandFk(){
	db,err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	_, err = db.Exec(`call crear_pks()`)
	
	if err != nil{
		log.Fatalf("error al carga las PK")
		}
	
	_, err = db.Exec(`call crear_fks()`)
	
	if err != nil{
		log.Fatalf("error al carga las PK")
		}
	}

func DeletePkandFk(){
	db,err := sql.Open("postgres", "user=postgres host=localhost dbname=postgres sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	
	_, err = db.Exec(`call borrar_pks()`)
	
	if err != nil{
		log.Fatalf("error al carga las PK")
		}
	
	_, err = db.Exec(`call borrar_fks()`)
	
	if err != nil{
		log.Fatalf("error al carga las PK")
		}
	}
	}


func main() {
	prendido := true
	
	var opcion int
	fmt.Println("## Menú ##")
	fmt.Println("Elegí una opción: ")
	fmt.Println("1  Crear base de datos")
	fmt.Println("2  Crear tablas")  // < --creo que este se tendria que eliminar 
	fmt.Println("3  Agregar PKs y FKs")   //porque ya creamos las tablas en la base de datos - claudio
	fmt.Println("4  Eliminar PKs y FKs")
	fmt.Println("5  Cargar datos")
	fmt.Println("6  Crear stored procedures y triggers")
	fmt.Println("7  Iniciar pruebas")
	fmt.Println("8  Cargar datos en BoltDB")
	fmt.Println("0  Salir")
	
	for prendido {
		fmt.Scanln(&opcion)
		switch opcion{
			case 1:
				createDatabase()
			case 2:
				fmt.println("las tablas se crean al carga la base de datos")
			case 3:
				AddPKandFk()
			case 4:
				DeletePkandFk()
			case 5:
				LoadData()
			case 6:
				fmt.println("NO ESTA IMPLEMENTADO")
			case 7:
				fmt.println("NO ESTA IMPLEMENTADO")
			case 8:
				fmt.println("las tablas se crean al carga la base de datos")
			case 0:
				fmt.println("Chau\033[35m :) \033[0m")
				prendido = false
			default:
				fmt.println("\033[31mNumero fuera de rango\033[0m vuelva a ingresar un valor")
		}
	}
}
