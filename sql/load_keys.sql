-- PKs
alter table cliente add constraint cliente_pk primary key (id_cliente);
alter table aeropuerto add constraint aeropuerto_pk primary key (id_aeropuerto);
alter table ruta add constraint ruta_pk primary key (nro_ruta);
alter table vuelo add constraint vuelo_pk primary key (id_vuelo);
alter table reserva_pasaje add constraint reserva_pk primary key (id_reserva);
alter table error add constraint error_pk primary key (id_error);
alter table envio_email add constraint email_pk primary key (id_email);
alter table datos_de_prueba add constraint prueba_pk primary key (id_orden);
-- FKs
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
