-- Apertura de vuelo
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
		-- select coalesce(max(id_error),0)+1 into v_id_error from error;

		insert into error(
			operacion, nro_ruta, f_salida_vuelo,
			nro_asientos_totales, id_vuelo, id_cliente, id_reserva,
			nro_asiento, f_error, motivo
		)
		values(
			'apertura', p_nro_ruta,
			(p_fecha::timestamp + p_hora), p_asientos,
			null, null, null, null, v_now,
			'Numero de ruta no valido'
		)
		returning id_error into v_id_error;

		return -1;
	end if;

-- Reserva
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
$$ language plpgsql;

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
	insert into envio_email(id_email,f_generacion,email_cliente,asunto,f_envio,estado)
	values(id_e,localtimestamp(0),email_c,'CheapFlights - reserva de pasaje',localtimestamp(0),'reservado');

	return new;
end;
$$
language plpgsql;

-- Check-in
create or replace function check_in_asiento(p_id_reserva int, p_id_cliente int, p_nro_asiento int)
returns boolean as $$
declare
    v_operacion char(10) default 'check-in';
    v_id_error int;
    v_reserva reserva_pasaje%rowtype;
    v_asientos_totales int;
begin
    select * into v_reserva from reserva_pasaje
    where id_reserva = p_id_reserva and id_cliente = p_id_cliente;

    -- 1. El id de reserva debe estar asociado a un cliente
    if not found then
        --select coalesce(max(id_error),0)+1 into v_id_error from error;
        insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
        values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'ID de reserva no valido.')
        returning id_error into v_id_error;
        return false;
    end if;

    -- 2. El estado del registro correspondiente debe ser "reservado".
    if v_reserva.estado <> 'reservado' then
        -- select coalesce(max(id_error), 0)+1 into v_id_error from error;
        insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
		values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'Check-in ya realizado para el id de reserva.' )
		returning id_error into v_id_error;
		return false;
	end if;

	-- 3. El número de asiento debe tener un rango válido para el id del vuelo correspondiente.
	select nro_asientos_totales into v_asientos_totales from vuelo where id_vuelo = v_reserva.id_vuelo;

	if not (p_nro_asiento between 1 and v_asientos_totales) then
		-- select coalesce(max(id_error), 0)+1 into v_id_error from error;
		insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
		values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'Número de asiento inexistente.')
		returning id_error into v_id_error;
		return false;
	end if;

	-- 4. El número de asiento debe estar confirmado
	if exists( select 1 from reserva_pasaje
		where id_vuelo = v_reserva.id_vuelo
		and nro_asiento = p_nro_asiento
		and estado = 'confirmado') then
		    -- select coalesce(max(id_error), 0)+1 into v_id_error from error;
			insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
			values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'Número de asiento ya ocupado.')
			returning id_error into v_id_error;
			return false;
	end if;

	-- Actualización del registro.
	update reserva_pasaje
	set
	    estado = 'confirmado',
		f_check_in = localtimestamp(0),
		nro_asiento = p_nro_asiento
	where id_reserva = p_id_reserva;
    return true;
end;
$$ language plpgsql;
