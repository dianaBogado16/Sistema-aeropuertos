-- SPs de apertura de vuelos
create or replace function ingreso_reservas_trigger()
returns trigger as
$$
begin
	if not exists (select 1 from vuelo where id_vuelo=new.id_vuelo) then
		raise exception 'el vuelo no existe';
	end if;
	if not exists (select 1 from cliente where id_cliente=new.id_cliente) then
		raise exception 'el cliente no existe';
	end if;

	if (select nro_asientos_disponibles from vuelo where id_vuelo=new.id_vuelo) <= 0 then
		raise exception 'el vuelo ya esta lleno';
	end if;

	return new;
end;
$$
language plpgsql;

create or replace function apertura_vuelo(
	p_nro_ruta int,
	p_fecha date,
	p_hora time,
	p_asientos int

)

returns int
as $$
declare
	v_id_vuelo int;
	v_id_error int;
	v_now timestampt := localtimestamp(0);
begin

	if not exists ( select 1 from ruta where nro_ruta = p_nro_ruta) then
		select coalesce(max(id_error),0)+1 into v_id_error from error;

		insert into error(
			id_error. operacion, nro_ruta, f_salida_vuelo,
			nro_asientos_totales, id_vuelo, id_cliente, id_reserva,
			nro_asiento, f_error, motivo
		)
		values(
			v_id_error, 'apertura', p_nro_ruta,
			(p_fecha::timestamp + p_hora), p_asientos,
			null, null, null, null, v_now,
			'Numero de ruta no valido'
		);

		return -1;
	end if;

--incompleto... faltan mas validaciones del sp
create or replace function reducir_asiento_trigger()
returns trigger as
$$
declare
	asientos int;
	id_e int;
	email_c text;
begin
	select nro_asientos_disponibles into asientos from vuelo where id_vuelo=new.id_vuelo;
	asientos := asientos -1;

	update vuelo set nro_asientos_disponibles = asientos where id_vuelo = new.id_vuelo;

	 --falta el isolation "investigar" claudio

	-- esmuy incompleto el email pero les tendria que dejar trabajar con el check-in
	select coalesce(max(id_email),0)+1 into id_e from envio_email;
	select email into email_c from cliente where id_cliente = new.id_cliente;
	insert into envio_email(id_email,f_generacion,email_cliente,asunto,f_envio,estado) values(id_e,localtimestamp(0),email_c,'CheapFlights - reserva de pasaje',localtimestamp(0),'reservado');

	return new;
end;
$$
language plpgsql;


-- Stored Procedures de check-in
create or replace function check_in_asiento(r_id_reserva int, c_id_cliente int, c_nro_asiento int)
returns boolean as $$
declare
    v_operacion char(10) default 'check-in';
    v_id_error int;
begin
    -- Validaciones
    
    -- El id de reserva debe estar asociado a un cliente
    if not exists (select 1 from reserva_pasaje where id_reserva = r_id_reserva and id_cliente = c_id_cliente) then
        select coalesce(max(id_error),0)+1 into v_id_error from error;
        insert into error(id_error, operacion, id_reserva, id_cliente, f_error, motivo)
        values(v_id_error, v_operacion, r_id_reserva, c_id_cliente, localtimestamp(0), 'id de reserva no valido');
        return false;
    end if;
    
    -- El estado del registro correspondiente debe ser "reservado".
    if not exists (select 1 from reserva_pasaje 
		where id_reserva = r_id_reserva 
		and id_cliente = c_id_cliente 
		and estado = 'reservado') then 
			select coalesce(max(id_error), 0)+1 into v_id_error from error;
			insert into error(id_error, operacion, id_reserva, id_cliente, f_error, motivo)
			values(v_id_error, v_operacion, r_id_reserva, c_id_cliente, localtimestamp(0), 'Check-in ya realizado para el id de reserva' )
			return false;
	end if;
	
	-- El número de asiento debe tener un rango válido para el id del vuelo correspondiente.
	if not exists(
		select 1 from reserva_pasaje 
		where id_reserva = r_id_reserva
		and id_cliente = c_id_cliente
		and nro_asiento > 0
		and nro_asiento <= (select nro_asientos_totales from vuelo where vuelo.id_vuelo = reserva_pasaje.id_vuelo)) then
			select coalesce(max(id_error), 0)+1 into v_id_error from error;
			insert into error(id_error, operacion, id_reserva, id_cliente, f_error, motivo)
			values(v_id_error, v_operacion, r_id_reserva, c_id_cliente, localtimestamp(0), 'Número de asiento inexistente.')
			return false;
	end if;

	-- El número de asiento debe estar confirmado
	if exists(
		select 1 from reserva_pasaje
		where nro_asiento = reserva_pasaje.nro_asiento
		and reserva_pasaje.estado = 'confirmado') then
			select coalesce(max(id_error), 0)+1 into v_id_error from error;
			insert into error(id_error, operacion, id_reserva, id_cliente, f_error, motivo)
			values(v_id_error, v_operacion, r_id_reserva, c_id_cliente, localtimestamp(0), 'Número de asiento ya ocupado.')
			return false;
	end if;

    return true;
end;
$$ language plpgsql;
