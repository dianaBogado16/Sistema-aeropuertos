# Trabajo Práctico Base De Datos I

#### Integrantes:
- Aguirre Dolores Guillermina <guillermina.d.aguirre@gmail.com>
- Bogado Diana Milagros <bogadodiana308@gmail.com>
- Galarza Claudio Andres <andrewgalar@gmail.com>
- Martinez Nicolas Eduardo <nicolasemartinez@outlook.com>

(COM-01)
#### Docentes:
- Hernan Rondelli
- Ximena Ebertz

#### Tabla de contenidos
1. [Introducción](#introduccion)
2. [Descripción](#descripcion)
3. [Implementación](#implementacion)
5. [Conclusión](#conclusion)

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
<a name="descripcion">

## Descripción
Se  abordan conceptos fundamentales incluyendo el uso del lenguaje de programación **Go**,
la creación de estructuras de datos en **SQL** aprendiendo su sintaxis y el manejo de archivos
JSON como medio de entrada y salida de información, ademas de afianzar
los conocimientos sobre control de versiones al ir actualizando semana a semana
los cambios del programa en GitLab.

Durante el desarrollo del trabajo se presentaron dificultades iniciales al intentar la
inserción de datos proveniente de los archivos **JSON** ya que descubrimos que el error
provenia de la transformación de cadenas de texto (String) a el tipo fechas (Date/timestamp).
Tambien encontramos inconvenientes al cargar los datos en las estructuras (structs) de Go ya que las 
variables declaradas con letra inicial minuscula son privadas y no pueden mapearse desde JSON.
Una vez corregidos estos errores los datoss pudieron ser cargados correctamente 
en las tablas del sistema.

En esta etapa del proyecto incorporamos el uso de **SP(Stored Procedures)** que se trabajaron dentro de **PostgreSQL**, 
que pueden ser ejecutados desde el menu principal.
Atraves de los SP impementamos las validaciones de:
- Apertura de vuelos
- Reserva de pasajes
- CheckIn
- Anulación de pasajes

Además, todo el desarrollo se realizó dentro de la maquina virtual configurada en Oracle VirtualBox 
utilizando **Linux**. El entorno nos permitió trabajar de forma aislada y trabajar con herramientas propias
de Linux como la terminal, la gestion de directorios y la ejecucion de comandos necesarios
para compilar cosas como el menu principal del trabajo que esta en un archivo Go. 

En cuanto al **isolation level** en primer lugar se consideró para la función de apertura_vuelo 
utilizar el nivel predeterminado del mismo que se encuentra en postgres(read Committed) debido que la funcion no tiene/no realiza ninguna
modificación a tabla y no presenta inconvenientes al ingresar dos aperturas al mismo tiempo
ni modifica ninguno de los recursos compartidos críticos.

En cambio, con la función de reseva_pasaje y anulacion_reserva se prefierió utilizar el isolation level "serializable" debido a que
ambas funciones modifican una variable con valor un limitado que necesitan saber si están siendo utilizados(asientos_disponibles).
El serializable permite que las transferencias sean secuenciales e impide conflictos de concurrencia, de esta manera 
evita algún posible error sobre la cantidad de asientos disponibles, con una pequeña desventaja de un overhead adicional.

Por ultimo el metodo check-in-reserva, que se opto por utilizar también serializable, 
porque si dos transferencia buscan alterar el estado del pasaje de reservado a check-in o incluso a anulado,
pero tambien si buscan reservar el mismo asiento, la ejecucion secuencia de las transferencias evitaria que 
una transferencia "pise" el valor de las otra, como por ejemplo si se realiza un check-in y una anulación.

No obtante, también se pensó en utilizar el repeatable read con un for update en las zonas criticas
de la función pero no se utilizó por falta de comprensión sobre las diferencia con la serializable.

---
<a name="implementacion">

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

### SP

En el **siguiente Stored Procedures** se puede ver la lógica necesaria para iniciar un vuelo en el sistema.
Recibe como parametros el numero de ruta, la fecha, la hora y la cantidad total de asientos. 
Devuelve el identificador del vuelo creado o -1 en caso de error.
Se toma el recaudo de :
- Ver si existe la ruta
- Verificar si la fecha y hora de apertura no sean anteriores al momento actual, ya que por lógica no tiene sentido
- Corroborar que la cantidad de asientos sea válida (>=0).

En caso de error en cualquiera de las validaciones se registra el error en una tabla, indicando 
la operacion fallida con su motivo y devuelve -1 para notificar que el alta no es válida.
En caso de que las validaciones sean pasadas de manera satisfactoria se da de alta el vuelo.

A destacar también tenemos el hecho de que la columna id_vuelo está definida como un generated always as identity 
de modo que no hace falta calcular manualmente el id porque la base de datos lo genera automáticamente, con el
returning id_vuelo se captura el identificador recién generado y se guarda en la variable v_id_vuelo.
Finalmente la función devuelve el id del vuelo insertado lo cual permite que el sistema que llame al sp 
conozca inmediatamente el numero asignado al nuevo vuelo.

```sql
-- Apertura de vuelo
create or replace function apertura_vuelo(
	p_nro_ruta int,
	p_fecha date,
	p_hora time,
	p_asientos int

)

...

begin
	-- Verifico que la ruta existe
	if not exists (
		select 1 from ruta
		where nro_ruta = p_nro_ruta
	) then
		insert into error(
			operacion, nro_ruta, f_salida_vuelo,
			nro_asientos_totales, id_vuelo, id_cliente, id_reserva,
			nro_asiento, f_error, motivo
		)
		values(
			'apertura', p_nro_ruta,
			(p_fecha::timestamp + p_hora), p_asientos,
			null, null, null, null, v_now,
			'Numero de ruta no valido'
		)
		returning id_error into v_id_error;

		return -1;
	end if;

	...
	
end;
$$ language plpgsql;
```

### BoltDB

Para construir una base de datos con un modelo *no relacional* se implementó **BoltDB**. En primer lugar, como fue anteriormente mencionado se conectó la base de datos desde go y luego pudimos
reutilizar parte del código creado anteriormente como por ejemplo los **Strucks** que sirvieron como base para guardar datos ya sea mediante los archivos *Json* o utilizando una carga de datos manual.

La carga de datos en **BoltDB** nos permitió comparar mediante la práctica como funciona un modelo no relacional
en comparación a lo que estuvimos trabajando anteriormente. Luego de guardar la información dentro de buckets, observamos la diferencia
principal con **Sql** al ofrecer una estructura más flexible.

#### Carga de datos manual.
```go
func loadBoltVuelos(db *bolt.DB) {
	vuelo1 := Vuelo{1, 5050, "2025-11-30", "14:00:00", 170, 168}
	...
	vuelos := []Vuelo{vuelo1, vuelo2, vuelo3, vuelo4, vuelo5, vuelo6}

	for _, vuelo := range vuelos {
		data, err := json.Marshal(vuelo)
		if err != nil {
			log.Fatal(err)
		}
		CreateUpdate(db, "vuelo", []byte(strconv.Itoa(vuelo.IdVuelo)), data)
	}
	fmt.Printf("Vuelos creados:\n")
...
```

#### Carga de datos desde json.
```go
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
...
```


### Triggers

```sql
create trigger email_reserva_pasaje
after update on reserva_pasaje
for each row
...
``` 

Los triggers toman importancia para la tabla envio_email. Cuando una reserva es creada correctamente mediante el ** Stored Procedure** correspondiente, se inserta un nuevo registroautomáticamente en la tabla anteriormente dicho. Así como sucede para la reserva de un nuevo pasaje también ocurre para su cancelación y check-in de asiento. A diferencia de los stored procedures, no toman parámetros y se les puede indicar si deben ser ejecutados antes o luego de una inserción y/o actualización de un registro.

---
<a name="conclusion">

## Conclusión

El desarrollo de este trabajo practico nos permitió afianzar conocimentos de proramación, 
manejo de estructuras de datos, diseño de bases de datos. Además, el uso de SP y triggers
nos dio una primera aproximación a la logica de SQL, permitiendonos compreder mejor el uso 
de las bases de datos y automatizar validaciones.
También resulto muy valiosa la experiencia de utilizar GitLab para mantener el control de las versiones del código de manera organizada y
trabajar de manera colaborativa al aprender a usar la herramienta GitLab con la que no
habiamos tenido tanto contacto anteriormente.
Ademas de lograr una compresión mas solida del desarrollo de aplicaciones que interactuan con bases de datos reales.






>>>>>>> Stashed changes
