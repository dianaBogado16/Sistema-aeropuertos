drop trigger if exists verificacion_de_ingreso_de_reserva on reserva_pasaje;

create trigger verificacion_de_ingreso_de_reserva
before insert on reserva_pasaje
for each row
execute function ingreso_reservas_trigger();

drop trigger if exists envio_email_confirmacion_check_in on reserva_pasaje;

create trigger email_checkin_trigger
after insert on reserva_pasaje
for each row
when (new.estado = 'confirmado')
execute function envio_email_checkin();
