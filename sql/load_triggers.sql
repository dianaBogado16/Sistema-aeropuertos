-- Triggers de apertura de vuelos

drop trigger if exists verificacion_de_ingreso_de_reserva on reserva_pasaje;

create trigger verificacion_de_ingreso_de_reserva
before insert on reserva_pasaje
for each row
execute function ingreso_reservas_trigger();


drop trigger if exists reduccion_de_asiento_por_reserva on reserva_pasaje;

create or replace trigger reduccion_de_asiento_por_reserva
after insert on reserva_pasaje
for each row
execute function reducir_asiento_trigger();
