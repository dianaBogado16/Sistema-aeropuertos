create trigger email_reserva_pasaje
after update on reserva_pasaje
for each row
execute function envio_email_reserva();

create trigger email_checkin_trigger
after update or insert on reserva_pasaje
for each row
when (new.estado = 'confirmado')
execute function envio_email_checkin();

create trigger email_anulacion_trigger
after update or insert on reserva_pasaje
for each row
when (new.estado = 'anulado')
execute function envio_email_anulacion();
