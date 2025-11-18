create trigger verificacion_de_ingreso_de_reserva
before insert on reserva_pasaje
for each row
execute function ingreso_reservas_trigger();

create trigger email_checkin_trigger
before update or insert on reserva_pasaje
for each row
when (new.estado = 'confirmado')
execute function envio_email_checkin();

create trigger email_anulacion_trigger
after update or insert on reserva_pasaje
for each row
when (new.estado = 'anulacion')
execute function envio_email_anulacion();
