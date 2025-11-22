# Trabajo Práctico Base De Datos I

Integrantes:
- Aguirre Dolores Guillermina <guillermina.d.aguirre@gmail.com>
- Bogado Diana Milagros <bogadodiana308@gmail.com>
- Galarza Claudio Andres <andrewgalar@gmail.com>
- Martinez Nicolas Eduardo <nicolasemartinez@outlook.com>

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

Ademas en esta etapa del proyecto incorporamos el uso de **SP(Stored Procedures)** que se trabajaron dentro de **PostgreSQL**, 
que pueden ser ejecutados desde el menu principal.
Atraves de los SP impementamos las validaciones de:
- Apertura de vuelos
- Reserva de pasajes
- CheckIn
- Anulación de pasajes


Además, todo el desarrollo se realizo dentro de la maquina virtual configurada en Oracle VirtualBox 
utilizando Linux. El entorno nos permitió trabajar de forma aislada y trabajar con herramientas propias
de Linux como la terminal, la gestion de directorios y la ejecucion de comandos necesarios
para compilar cosas como el menu principal del trabajo que esta en un archivo Go. 
Para la decisión de el isolation level se considero para la función de apertura_vuelo 

Además, todo el desarrollo se realizó dentro de la maquina virtual configurada en Oracle VirtualBox 
utilizando **Linux**. El entorno nos permitió trabajar de forma aislada y trabajar con herramientas propias
de Linux como la terminal, la gestion de directorios y la ejecucion de comandos necesarios
para compilar cosas como el menu principal del trabajo que esta en un archivo Go. 

Para la decisión de el **isolation level** se considero para la función de apertura_vuelo 
al utilizar el nivel predetermindo de isolation de postgres(read Committed) debido que la funcion no tiene 
no realiza modificacion a tabla y no es problema que se ingresen dos aperturas al mismo tiempo
ni modifica algun recursos compartidos críticos.
En cambio con reseva_pasaje y anulacion_reserva se prefierio el isolation level "serializable" debido que
ambas funciones modifican una variable con valor limitado que necesitan precisos(asientos_disponibles), 
con el serializable permitiria que las transferencias sean secuenciales y evitando conflictos de concurrencia
y desinformacion de la cantidad de asientos disponibles, con la desventaja de el overhead adicional.
<<<<<<< Updated upstream
por ultimo el metodo check-in-reserva, que se opto por utilizar tambien serialible, 
porque si dos transferencia buscan alterar el estado del pasaje de reservado a check-in o incluso a anulado,
pero tambien si buscan reservar el mismo asiento, la ejecucion secuencia de las transferencias evitaria que 
una transferencia "pise" el valor de las otra, como por ejemplo si se realiza un check-in y una anulacion .
No obtante, tambien se penso en utilizar el repeatable read con un for update en las zonas criticas
de la funcion pero no se utilizo por falta de comprension sobre las diferencia con la serializable 

---


<a name="implementacion">

## Implementación

### Go
Parte de este trabajo práctico fue desarrollado en Go. Se podría decir que fue el intermedio entre la información obtenida a partir de los .json y su correspondiente integración a la base de datos SQL,
evitando la inserción manual de datos vía terminal.

por ultimo el metodo check-in-reserva, que se opto por utilizar también serializable, 
porque si dos transferencia buscan alterar el estado del pasaje de reservado a check-in o incluso a anulado,
pero tambien si buscan reservar el mismo asiento, la ejecucion secuencia de las transferencias evitaria que 
una transferencia "pise" el valor de las otra, como por ejemplo si se realiza un check-in y una anulación .

No obtante, también se penso en utilizar el repeatable read con un for update en las zonas criticas
de la función pero no se utilizó por falta de comprensión sobre las diferencia con la serializable.

### SP

En el **siguiente Stored Procedures** se puede ver la lógica necesaria para iniciar un vuelo en el sistema.
Recibe como parametros el numero de ruta, la fecha, la hora y la cantidad total de asientos. 
Devuelve el identificador del vuelo creado o -1 en caso de error.
Se toma el recaudo de :
- Ver si existe la ruta
- Verificar si la fecha y hora de apertura no sean anteriores al momento actual, ya que por lógica no tiene sentido
- Corroborar que la cantidad de asientos sea valida (>=0)
En caso de error en cualquiera de las validaciones se registra el error en una tabla, indicando 
la operacion fallida y su motivo y se devuelve -1 para notificar que el alta no es valida
En caso de que las validaciones sean pasadas de manera satisfactoria se da de alta el vuelo

A destacar también tenemos el hecho de que la columna id_vuelo esta definida como un generated always as identity 
de modo que no hace falta calcular manualmente el id porque la base de datos lo genera automáticamente, con el
returning id_vuelo se captura el identificador recién generado y se guarda en la variable v_id_vuelo.
Finalmente la función devuelve el id del vuelo insertado lo cual permite que el sistema que llame al sp 
conozca inmediatamente el numero asignado al nuevo vuelo

--- 
-- Apertura de vuelo
create or replace function apertura_vuelo(
	p_nro_ruta int,
	p_fecha date,
	p_hora time,
	p_asientos int

)
returns int as $$
declare
	v_id_vuelo int;
	v_id_error int;
	v_now timestamp := localtimestamp(0);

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

	-- fecha y hora de inicio deben ser posteriores a la hora actual
	if(p_fecha::timestamp + p_hora) <= v_now then
		insert into error(
			operacion, nro_ruta, f_salida_vuelo,
			nro_asientos_totales, id_vuelo, id_cliente,
			id_reserva, nro_asiento, f_error, motivo
		)
		values(
			'apertura', p_nro_ruta,
			(p_fecha::timestamp + p_hora), p_asientos,
			null, null, null, null, v_now,
			'no se permite abrir un nuevo vuelo con retroactividadd'
		)
		returning id_error into v_id_error;

		return -1;
	end if;

	-- cant. total de asientos debe ser mayor a 0
	if p_asientos <=0 then
		insert into error(
			operacion, nro_ruta, f_salida_vuelo,
			nro_asientos_totales, id_vuelo, id_cliente,
			id_reserva, nro_asiento, f_error, motivo
		)
		values(
			'apertura', p_nro_ruta,
			(p_fecha::timestamp + p_hora), p_asientos,
			null, null, null, null, v_now,
			'no se permite abrir un vuelo sin asientos disponibles'
		)
		returning id_error into v_id_error;

		return -1;
	end if;

	-- si todo sale bien, inserto el vuelo

	insert into vuelo(
		nro_ruta, fecha_salida, hora_salida,
		nro_asientos_totales, nro_asientos_disponibles
	)
	values(
		p_nro_ruta, p_fecha, p_hora,
		p_asientos, p_asientos
	)
	returning id_vuelo into v_id_vuelo;

	return v_id_vuelo;

end;
$$ language plpgsql;

---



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

<a name="conclusion">
## Conclusión

El desarrollo de este trabajo practico nos permitió afianzar conocimentos de proramación, 
manejo de estructuras de datos, diseño de bases de datos. Además, el uso de SP y triggers
nos dio una primera aproximación a la logica de SQL, permitiendonos compreder mejor el uso 
de las bases de datos y automatizar validaciones.
También resulto muy valiosa la experiencia de utilizar GitLab para mantener el control de las versiones del código de manera organizada y
trabajar de manera colaborativa al aprender a usar la herramienta GitLab con la que no
habiamos tenido tanto contacto anteriormente.
Ademas de lograr una compresión mas solida del desarrollo de aplicaciones que interactuan con bases de datos reales




>>>>>>> Stashed changes
