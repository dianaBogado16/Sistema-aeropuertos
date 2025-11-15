# Trabajo Práctico Base De Datos I

#### Tabla de contenidos

1. [Introducción](#introduccion)
2. [Descripción](#descripcion)
3. [Implementación](#implementacion)
      - [Check-in](#checkin)

---
<a name="introduccion" >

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
provenia de la transformación de cadenas de texto String a el tipo fechas Date

Además en la carga de los datos del JSON al struck generado retornaba una lista de struck vacios
debido a que no sabiamos que si las varibles del struck empezaban por minuscula, se convertian en
variable privadas sin la posibilidad de cambiarlo, con todo esto arreglado ya se pudieron cargar los datos
a las tablas correspondientes.

---

---
<a name="implementacion" >
## Implementación


<a name="checkin" >
#### ✅ Check-In


---

## Conclusión
