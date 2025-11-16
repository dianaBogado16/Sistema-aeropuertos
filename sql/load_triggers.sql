create trigger verificacion_de_ingreso_de_reserva
before insert on reserva_pasaje
for each row
execute function ingreso_reservas_trigger();

create trigger email_checkin_trigger
after update on reserva_pasaje
for each row
when (new.estado = 'confirmado' and old.estado <> 'confirmado')
execute function envio_email_checkin();
