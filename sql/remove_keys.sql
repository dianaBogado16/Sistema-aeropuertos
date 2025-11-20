 -- FKs.
 alter table ruta drop constraint ruta_origen_fk;
 alter table ruta drop constraint ruta_destino_fk;
 alter table vuelo drop constraint vuelo_ruta_fk;
 alter table reserva_pasaje drop constraint reserva_vuelo_fk;
 alter table reserva_pasaje drop constraint reserva_cliente_fk;
 alter table error drop constraint error_ruta_fk;
 alter table error drop constraint error_vuelo_fk;
 alter table error drop constraint error_cliente_fk;
 alter table error drop constraint error_reserva_fk;


 -- PKs.
 alter table cliente drop constraint cliente_pk;
 alter table aeropuerto drop constraint aeropuerto_pk;
 alter table ruta drop constraint ruta_pk;
 alter table vuelo drop constraint vuelo_pk;
 alter table reserva_pasaje drop constraint reserva_pk;
 alter table error drop constraint error_pk;
 alter table envio_email drop constraint email_pk;
 
 -- Eliminar identidad tabla error.
 alter table error alter column id_error drop identity if exists;
 alter table error alter column id_error drop not null;

 -- Eliminar identidad tabla envío email.
alter table envio_email alter column id_email drop identity if exists;
alter table envio_email alter column id_email drop not null;

 -- Eliminar identidad tabla id reserva.
alter table reserva_pasaje alter column id_reserva drop identity if exists;
alter table reserva_pasaje alter column id_reserva drop not null;

--Eliminar identidad tabla id vuelo
alter table vuelo alter column id_vuelo drop identity if exists;
alter table vuelo alter column id_vuelo drop not null;

