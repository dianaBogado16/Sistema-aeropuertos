# Trabajo Práctico Base De Datos I

Aguirre Dolores Guillermina <guillermina.d.aguirre@gmail.com>
Bogado Diana Milagros <bogadodiana308@gmail.com>
Galarza Claudio Andres <andrewgalar@gmail.com>
Martinez Nicolas Eduardo <nicolasemartinez@outlook.com>

(COM-01)

Docentes:
- Hernan Rondelli
- Ximena Ebertz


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

---
<a name="implementacion" >
## Implementación



## Conclusión

El desarrollo de este trabajo practico nos permitió afianzar conocimentos de proramación, 
manejo de estructuras de datos, diseño de bases de datos. Además, el uso de SP y triggers
nos dio una primera aproximación a la logica de SQL, permitiendonos compreder mejor el uso 
de las bases de datos y automatizar validaciones.
También resulto muy valiosa la experiencia de utilizar GitLab para mantener el control de las versiones del código de manera organizada y
trabajar de manera colaborativa al aprender a usar la herramienta GitLab con la que no
habiamos tenido tanto contacto anteriormente.
Ademas de lograr una compresión mas solida del desarrollo de aplicaciones que interactuan con bases de datos reales


---

## Conclusión
