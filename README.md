# Trabajo Pràctico Base De Datos I


##Introducciòn

> [!WARNING]
> Corrijan la ortografía, plz
> Usen los acentos correctos: no existe la palabra 'pràctico'
> Informe pobre, traten de completarlo.

 En el presente trabajo pràctico se presenta el modelo de datos utilizado
para almacenar y manejar la informacion de la reserva de pasajes de avion,
de los clientes de la empresa 'CheapFlights'

El sistema debe ser el encagrado de poder administrar el calendario de vuelos
, la reserva y el check in de los asientos asi como tambien poder
preservar la informaciòn de los clientes, los aeropuertos, y de las
rutas que utilizan los aviones.

Ademas de encargarse de informar a los clientes cuando se realice una reserva
un check-in o una anulacion de algun pasaje.


## Descripcion


Se  abordan conceptos fundamentales incluyendo el uso del lenguaje de programaciòn Go,
la creaciòn de estructuras de datos en SQL aprendiendo su sintaxis y el manejo de archivos
JSON como medio de entrada y salida de informaciòn, ademas de afianzar
los conocimientos sobre control de versiones al ir actualizando semana a semana
los cambios del programa en GitLab.


Durante el desarrollo del trabajo se presentaron dificultades iniciales al intentar la
inserciòn de datos proveniente de los archivos JSON ya que descubrimos que el error
provenia de la transformacion de cadenas de texto String a el tipo fechas Date

Ademas a esto la carga de los datos del JSON al struck generado retornaba una lista de struck vacios
debido a que no sabiamos que si las varibles del struck empezaban por minuscula, se convertian en
variable privadas si la posibilidad de cambiarlo. Con todo esto arreglado ya se puedo cargar los datos
a las tablas correspondiente.


## Implementaciòn

## Conclusiòn


