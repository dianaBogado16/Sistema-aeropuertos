-- Triggers de apertura de vuelos

drop trigger if exists verificacion_de_ingreso_de_reserva on reserva_pasaje;

create trigger verificacion_de_ingreso_de_reserva
esto debe ser AFTER, porque el insert puede fallar y ustedes envian el email de confirmación antes de insertar
before insert on reserva_pasaje
for each row
execute function ingreso_reservas_trigger();



