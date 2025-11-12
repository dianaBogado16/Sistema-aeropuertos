drop database if exists aguirre_martinez_galarza_bogado_db1;
create database aguirre_martinez_galarza_bogado_db1;
\c aguirre_martinez_galarza_bogado_db1

create table cliente(
    id_cliente                  int,
    nombre                      text,
    apellido                    text,
    dni                         int,
    fecha_nacimiento            date,
    telefono                    char(12),
    email                       text
);

create table aeropuerto(
    id_aeropuerto               char(3),
    nombre                      text,
    localidad                   text,
    provincia                   text
);

create table ruta(
    nro_ruta                    int,
    id_aeropuerto_origen        char(3),
    id_aeropuerto_destino       char(3),
    duracion                    interval
);

create table vuelo(
    id_vuelo                    int,
    nro_ruta                    int,
    fecha_salida                date,
    hora_salida                 time,
    nro_asientos_totales        int,
    nro_asientos_disponibles    int
);

-- 1 <= nro_asiento <= vuelo.nro_asientos_totales. Se graba en check-in
-- estado: reservado, confirmado, anulado
create table reserva_pasaje(
    id_reserva                  serial,
    id_vuelo                    int,
    id_cliente                  int,
    f_reserva                   timestamp,
    nro_asiento                 int,
    f_check_in                  timestamp,
    estado                      char(10)
);

-- operacion: apertura, reserva, check-in, anulacion
create table error(
    id_error                    serial,
    operacion                   char(10),
    nro_ruta                    int,
    f_salida_vuelo              timestamp,
    nro_asientos_totales        int,
    id_vuelo                    int,
    id_cliente                  int,
    id_reserva                  int,
    nro_asiento                 int,
    f_error                     timestamp,
    motivo                      varchar(80)
);

-- estado: pendiente
create table envio_email(
    id_email                    serial,
    f_generacion                timestamp,
    email_cliente               text,
    asunto                      text,
    f_envio                     timestamp,
    estado                      char(10)
);

-- operacion: apertura, reserva, check-in, anulacion
create table datos_de_prueba(
    id_orden                    int,
    operacion                   char(10),
    nro_ruta                    int,
    f_salida_vuelo              timestamp,
    nro_asientos_totales        int,
    id_vuelo                    int,
    id_cliente                  int,
    id_reserva                  int,
    nro_asiento                 int

);

create or replace function crear_pks() returns void as $$
begin
    alter table cliente add constraint cliente_pk primary key (id_cliente);
    alter table aeropuerto add constraint aeropuerto_pk primary key (id_aeropuerto);
    alter table ruta add constraint ruta_pk primary key (nro_ruta);
    alter table vuelo add constraint vuelo_pk primary key (id_vuelo);
    alter table reserva_pasaje add constraint reserva_pk primary key (id_reserva);
    alter table error add constraint error_pk primary key (id_error);
    alter table envio_email add constraint email_pk primary key (id_email);
    alter table datos_de_prueba add constraint prueba_pk primary key (id_orden);

    raise notice 'PKs creadas! 😊';
end;
$$ language plpgsql;

create or replace function crear_fks() returns void as $$
begin
    alter table ruta add constraint ruta_origen_fk foreign key (id_aeropuerto_origen) references aeropuerto(id_aeropuerto);
    alter table ruta add constraint ruta_destino_fk foreign key (id_aeropuerto_destino) references aeropuerto(id_aeropuerto);
    alter table vuelo add constraint vuelo_ruta_fk foreign key (nro_ruta) references ruta(nro_ruta);
    alter table reserva_pasaje add constraint reserva_vuelo_fk foreign key (id_vuelo) references vuelo(id_vuelo);
    alter table reserva_pasaje add constraint reserva_cliente_fk foreign key (id_cliente) references cliente(id_cliente);
    alter table error add constraint error_ruta_fk foreign key (nro_ruta) references ruta(nro_ruta);
    alter table error add constraint error_vuelo_fk foreign key (id_vuelo) references vuelo(id_vuelo);
    alter table error add constraint error_cliente_fk foreign key (id_cliente) references cliente(id_cliente);
    alter table error add constraint error_reserva_fk foreign key (id_reserva) references reserva_pasaje(id_reserva);
    alter table datos_de_prueba add constraint prueba_ruta_fk foreign key (nro_ruta) references ruta(nro_ruta);
    alter table datos_de_prueba add constraint prueba_vuelo_fk foreign key (id_vuelo) references vuelo(id_vuelo);
    alter table datos_de_prueba add constraint prueba_cliente_fk foreign key (id_cliente) references cliente(id_cliente);
    alter table datos_de_prueba add constraint prueba_reserva_fk foreign key (id_reserva) references reserva_pasaje(id_reserva);

    raise notice 'FKs creadas! 😊';
end;
$$ language plpgsql;

create or replace function borrar_pks() returns void as $$
begin
    alter table cliente drop constraint cliente_pk;
    alter table aeropuerto drop constraint aeropuerto_pk;
    alter table ruta drop constraint ruta_pk;
    alter table vuelo drop constraint vuelo_pk;
    alter table reserva_pasaje drop constraint reserva_pk;
    alter table error drop constraint error_pk;
    alter table envio_email drop constraint email_pk;
    alter table datos_de_prueba drop constraint prueba_pk;

    raise notice 'PKs borradas... 😒';
end;
$$ language plpgsql;

create or replace function borrar_fks() returns void as $$
begin
    alter table ruta drop constraint ruta_origen_fk;
    alter table ruta drop constraint ruta_destino_fk;
    alter table vuelo drop constraint vuelo_ruta_fk;
    alter table reserva_pasaje drop constraint reserva_vuelo_fk;
    alter table reserva_pasaje drop constraint reserva_cliente_fk;
    alter table error drop constraint error_ruta_fk;
    alter table error drop constraint error_vuelo_fk;
    alter table error drop constraint error_cliente_fk;
    alter table error drop constraint error_reserva_fk;
    alter table datos_de_prueba drop constraint prueba_ruta_fk;
    alter table datos_de_prueba drop constraint prueba_vuelo_fk;
    alter table datos_de_prueba drop constraint prueba_cliente_fk;
    alter table datos_de_prueba drop constraint prueba_reserva_fk;

    raise notice 'FKs borradas... 😒';
end;
$$ language plpgsql;

create function ingreso_reservas_trigger() returns trigger as 
$$
begin
	if not exists (select 1 from vuelo where id_vuelo=new.id_vuelo)
		raise exception 'el vuelo no existe';
	end if;
	if not exists (select 1 from cliente where id_cliente==new.id_cliente) then
		raise exception 'el cliente no existe';
	end if;
	
	if (select nro_asiento_disponible from vuelo where id_vuelo=new.id_vuelo) <= 0 then
		raise exception 'el vuelo ya esta lleno';
	end if;

	return new;
end;
$$ language plpgsql


create trigger verficacion_de_ingreso_de_reserva 
before insert on reserva_pasaje
for each row 
execute procedure ingreso_reservas_trigger();


create function reducir_asiento_trigger() returns trigger as
$$
declare
	asientos int;
	email_c string;
begin
	select nro_asiento_disponible into asientos from vuelo where id_vuelo=new.id_vuelo;
	asientos := asientos -1;
	
	update vuelo set nro_asiento_disponible = asiento where id_vuelo = new.id_vuelo;   
	
	 --falta el isolation "investigar" claudio
	
	insert envio_email values(select toChar(localtimestamp(),'YY-MM-DD HH24:MI'),email_c,'CheapFlights - reserva de pasaje','asunto - falta todos los datos',select toChar(localtimestamp(),'YY-MM-DD HH24:MI'),"reservado");
	
	return new;
end;
$$ language plpgsql

create trigger reduccion_de_asiento_por_reserva
after insert on reserva_pasaje
for each row 
execute procedure reducior_asiento_trigger();

