# Trabajo Práctico Base De Datos I

Aguirre Dolores Guillermina <guillermina.d.aguirre@gmail.com>
Bogado Diana Milagros <bogadodiana308@gmail.com>
Galarza Claudio Andres <andrewgalar@gmail.com>
Martinez Nicolas Eduardo <nicolasemartinez@outlook.com>

#### Tabla de contenidos
1. [Introducción](#introduccion)
2. [Descripción](#descripcion)
3. [Implementación](#implementacion)
5. [Conclusión](#conclusion)


(COM-01)

Docentes:
- Hernan Rondelli
- Ximena Ebertz

---
<a name="introduccion">

##  Introducción
En el presente trabajo práctico se presenta el modelo de datos utilizado
para almacenar y manejar la informacion de la reserva de pasajes de avion,
de los clientes de la empresa 'CheapFlights'

El sistema debe ser el encargado de poder administrar el calendario de vuelos
, la reserva y el check in de los asientos asi como también poder
preservar la información de los clientes, los aeropuertos y de las
rutas que utilizan los aviones.

Ademas de encargarse de informar a los clientes cuando se realice una reserva
un check-in o una anulación de algun pasaje.

---
<a name="descripcion" >

## Descripción
Se  abordan conceptos fundamentales incluyendo el uso del lenguaje de programación Go,
la creación de estructuras de datos en SQL aprendiendo su sintaxis y el manejo de archivos
JSON como medio de entrada y salida de información, ademas de afianzar
los conocimientos sobre control de versiones al ir actualizando semana a semana
los cambios del programa en GitLab.
Durante el desarrollo del trabajo se presentaron dificultades iniciales al intentar la
inserción de datos proveniente de los archivos JSON ya que descubrimos que el error
provenia de la transformación de cadenas de texto (String) a el tipo fechas (Date/timestamp).
Tambien encontramos inconvenientes al cargar los datos en las estructuras (structs) de Go ya que las 
variables declaradas con letra inicial minuscula son privadas y no pueden mapearse desde JSON.
Una vez corregidos estos errores los datoss pudieron ser cargados correctamente 
en las tablas del sistema.

Ademas en esta etapa del proyecto incorporamos el uso de SP(Stored Procedures) que se trabajaron dentro de PostgreSQL, 
que pueden ser ejecutados desde el menu principal.
Atraves de los SP impementamos las validaciones de:
- apertura de vuelos
- reserva de pasajes
- checkIn
- Anulación de pasajes

Además, todo el desarrollo se realizo dentro de la maquina virtual configurada en Oracle VirtualBox 
utilizando Linux. El entorno nos permitió trabajar de forma aislada y trabajar con herramientas propias
de Linux como la terminal, la gestion de directorios y la ejecucion de comandos necesarios
para compilar cosas como el menu principal del trabajo que esta en un archivo Go. 
Para la decisión de el isolation level se considero para la función de apertura_vuelo 
utilizar el nivel predetermindo de isolation de postgres(read Committed) debido que la funcion no tiene 
no realiza modificacion a tabla y no es problema que se ingresen dos aperturas al mismo tiempo
ni modifica algun recursos compartidos críticos.
En cambio con reseva_pasaje y anulacion_reserva se prefierio el isolation level "serializable" debido que
ambas funciones modifican una variable con valor limitado que necesitan precisos(asientos_disponibles), 
con el serializable permitiria que las transferencias sean secuenciales y evitando conflictos de concurrencia
y desinformacion de la cantidad de asientos disponibles, con la desventaja de el overhead adicional.
por ultimo el metodo check-in-reserva, que se opto por utilizar tambien serialible, 
porque si dos transferencia buscan alterar el estado del pasaje de reservado a check-in o incluso a anulado,
pero tambien si buscan reservar el mismo asiento, la ejecucion secuencia de las transferencias evitaria que 
una transferencia "pise" el valor de las otra, como por ejemplo si se realiza un check-in y una anulacion .
No obtante, tambien se penso en utilizar el repeatable read con un for update en las zonas criticas
de la funcion pero no se utilizo por falta de comprension sobre las diferencia con la serializable 

---
<a name="implementacion" >

## Implementación

### Go
Parte de este trabajo práctico fue desarrollado en Go. Se podría decir que fue el intermedio entre la información obtenida a partir de los .json y su correspondiente integración a la base de datos SQL,
evitando la inserción manual de datos vía terminal.

#### Structs
```go
type Cliente struct {
	IdCliente int `json:"id_cliente"`
	...
}
```

Sin las *Structs* no hubiesemos podido lograr dos puntos claves de este trabajo. El primero fue transformar la información obtenida de los archivos .json mediante Unmarshal y su correspondiente integración en la base de datos Postgres. Aquí un problema temprano fue la mala práctica de utilizar un formato de todo minúsculas para los nombres por lo que el unmarshal no funcionaba correctamente.
BoltDB necesita de estructuras de datos para funcionar por lo que este fue el segundo punto clave, sin las estructuras creadas no se hubiese podido insertar ni leer correctamente los datos para comparar como funcionan las dos bases de datos.

#### *SQL.DB & *Bolt.DB
```go
func doSomething(db *sql.DB, db2 *bolt.DB) {
	...
}
```

La mayor problemática del trabajo práctico fue entender como podiamos establecer una *conexión con las bases de datos* a través de funciones. Lo primero que pensamos fue abrir una conexión a la base de datos cada vez que se necesitaba realizar una operación y uno de los problemas que trajo esto fue pérdida de datos debido a que las conexiones se abrian y se cerraban muy rápido.
Luego de investigar, descubrimos que una mejor práctica es pasar la conexión como parámetro a las funciones que lo necesiten, de esta manera se abre una única conexión y luego se cierra una vez las funciones terminen de ejecutarse. El ejemplo de esta ejecución se encuentra en el main.

#### Lectura de archivos
```go
archivo, err := os.ReadFile("sql/data.json")
if err != nil {
	log.Fatal(err)
}
...
```

Finalmente, la lectura de archivos a través del uso de la libreria *"os"* nos permitió el manejo de diversos archivos, almacenar los stored procedures y triggers dejando de esta manera, el directorio mejor organizado. La razón por la que no terminamos con un main.go con demasiadas líneas de código fue por la flexibilidad de poder leer y utilizar distintos archivos.

---
<a name="conclusion" >

## Conclusión
El desarrollo de este trabajo practico nos permitió afianzar conocimentos de proramación, 
manejo de estructuras de datos, diseño de bases de datos. Además, el uso de SP y triggers
nos dio una primera aproximación a la logica de SQL, permitiendonos compreder mejor el uso 
de las bases de datos y automatizar validaciones.
También resulto muy valiosa la experiencia de utilizar GitLab para mantener el control de las versiones del código de manera organizada y
trabajar de manera colaborativa al aprender a usar la herramienta GitLab con la que no
habiamos tenido tanto contacto anteriormente.
Ademas de lograr una compresión mas solida del desarrollo de aplicaciones que interactuan con bases de datos reales
