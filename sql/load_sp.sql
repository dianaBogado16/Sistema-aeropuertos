-- Apertura de vuelo
create or replace function apertura_vuelo(
	p_nro_ruta int,
	p_fecha date,
	p_hora time,
	p_asientos int

)
returns int as $$
declare
	v_id_vuelo int;
	v_id_error int;
	v_now timestamp := localtimestamp(0);

begin
	-- Verifico que la ruta existe
	if not exists (
		select 1 from ruta
		where nro_ruta = p_nro_ruta
	) then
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

	-- fecha y hora de inicio deben ser posteriores a la hora actual
	if(p_fecha::timestamp + p_hora) <= v_now then
		insert into error(
			operacion, nro_ruta, f_salida_vuelo,
			nro_asientos_totales, id_vuelo, id_cliente,
			id_reserva, nro_asiento, f_error, motivo
		)
		values(
			'apertura', p_nro_ruta,
			(p_fecha::timestamp + p_hora), p_asientos,
			null, null, null, null, v_now,
			'no se permite abrir un nuevo vuelo con retroactividadd'
		)
		returning id_error into v_id_error;

		return -1;
	end if;

	-- cant. total de asientos debe ser mayor a 0
	if p_asientos <=0 then
		insert into error(
			operacion, nro_ruta, f_salida_vuelo,
			nro_asientos_totales, id_vuelo, id_cliente,
			id_reserva, nro_asiento, f_error, motivo
		)
		values(
			'apertura', p_nro_ruta,
			(p_fecha::timestamp + p_hora), p_asientos,
			null, null, null, null, v_now,
			'no se permite abrir un vuelo sin asientos disponibles'
		)
		returning id_error into v_id_error;

		return -1;
	end if;

	-- si todo sale bien, inserto el vuelo

	insert into vuelo(
		nro_ruta, fecha_salida, hora_salida,
		nro_asientos_totales, nro_asientos_disponibles
	)
	values(
		p_nro_ruta, p_fecha, p_hora,
		p_asientos, p_asientos
	)
	returning id_vuelo into v_id_vuelo;

	return v_id_vuelo;

end;
$$ language plpgsql;















-- Reserva
create or replace function ingreso_reservas(n_id_vuelo int, n_id_cliente int, n_f_reserva timestamp)
returns int as
$$
declare
	op char(10) := 'reserva';
	asientos int;
	email_c text;
	cuerpo_email text;
	n_ruta int;
	f_vuelo timestamp;
	asientos_totales int;
	
	n_id_reserva int;

begin

	if not exists (select 1 from vuelo where id_vuelo=n_id_vuelo) then
		
		insert into error(operacion,id_vuelo, id_cliente, f_error, motivo)
		values(op,n_id_vuelo, n_id_cliente, localtimestamp(0), 'Reserva : el vuelo no existe');
		
		return -1;
		
	end if;
	
	select nro_ruta into n_ruta from vuelo where id_vuelo = n_id_vuelo;
	select fecha_salida into f_vuelo from vuelo where id_vuelo = n_id_vuelo;
	select nro_asientos_totales into asientos_totales from vuelo where id_vuelo = n_id_vuelo;
	
	if not exists (select 1 from cliente where id_cliente=n_id_cliente) then
	
		insert into error(operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo, id_cliente, f_error, motivo)
		values(op,n_ruta,f_vuelo,asientos_totales,n_id_vuelo, n_id_cliente , localtimestamp(0), 'Reserva : el cliente no existe');
		
		return -1;
		
	end if;

	if (select nro_asientos_disponibles from vuelo where id_vuelo=n_id_vuelo) <= 0 then
	
		insert into error(operacion,nro_ruta,f_salida_vuelo,nro_asientos_totales,id_vuelo, id_cliente, f_error, motivo)
		values(op,n_ruta,f_vuelo,asientos_totales,n_id_vuelo, n_id_cliente, localtimestamp(0), 'Reserva : el vuelo ya esta lleno');
		
		return -1;
		
	end if;
	
	insert into reserva_pasaje(id_vuelo,id_cliente,f_reserva,nro_asiento,f_check_in,estado) 
	values(n_id_vuelo,n_id_cliente,n_f_reserva,null,null,'reservado') 
	returning id_reserva into n_id_reserva ;

	select nro_asientos_disponibles into asientos from vuelo where id_vuelo=n_id_vuelo for update;  

	asientos := asientos - 1;

	update vuelo set nro_asientos_disponibles = asientos where id_vuelo = n_id_vuelo;
	
	return n_id_reserva;
end;
$$
language plpgsql;



create or replace function envio_email_reserva()
returns trigger as $$

declare
	v_email_cliente text;
	v_cuerpo_email text;
	v_id_email int;

begin

	v_cuerpo_email := crear_cuerpo_email(new.id_reserva, new.id_cliente, new.id_vuelo, 'reserva');
	select email into v_email_cliente from cliente where id_cliente = new.id_cliente;
	insert into envio_email(f_generacion, email_cliente, asunto, cuerpo, f_envio, estado)
	values(localtimestamp(0), v_email_cliente, 'CheapFlights - Check-in de Asiento', v_cuerpo_email, localtimestamp(0), 'reservado')
	returning id_email into v_id_email;
	
	return new;

end;
$$ language plpgsql;



create or replace function crear_cuerpo_email(p_id_reserva int, p_id_cliente int, p_id_vuelo int, p_operacion char(10))
returns text as $$
declare
	v_cuerpo text;
	v_aeropuerto_origen aeropuerto%rowtype;
	v_aeropuerto_destino aeropuerto%rowtype;
	v_fecha_salida date;

	v_nro_asiento int;

begin
	select * into v_aeropuerto_origen from aeropuerto
	where id_aeropuerto = (
		select r.id_aeropuerto_origen from ruta r
		where nro_ruta = (
			select nro_ruta from vuelo v
			where v.id_vuelo = p_id_vuelo
		)
	);

	select * into v_aeropuerto_destino from aeropuerto
	where id_aeropuerto = (
		select r.id_aeropuerto_destino from ruta r
		where nro_ruta = (
			select nro_ruta from vuelo v
			where v.id_vuelo = p_id_vuelo
		)
	);
	
	select fecha_salida into v_fecha_salida from vuelo where id_vuelo = p_id_vuelo;
	
	

	select nro_asiento into v_nro_asiento from reserva_pasaje where id_reserva = p_id_reserva;

	if p_operacion = 'reserva' then

		v_cuerpo := 'Estimado cliente,' || chr(10) ||
			'Su reserva ha sido realizada con éxito.' || chr(10) ||
			'ID de reserva: ' || p_id_reserva || chr(10) ||
			'ID de cliente: ' || p_id_cliente || chr(10) ||
			'ID de vuelo: ' || p_id_vuelo || chr(10) ||
			'Aeropuerto de origen: ' || v_aeropuerto_origen.nombre || chr(10) ||
			'ID Aeropuerto de origen: ' || v_aeropuerto_origen.id_aeropuerto || chr(10) ||
			'Localidad Aeropuerto de origen: ' || v_aeropuerto_origen.localidad || chr(10) ||
			'Provincia Aeropuerto de origen: ' || v_aeropuerto_origen.provincia || chr(10) ||
			'Aeropuerto de destino: ' || v_aeropuerto_destino.nombre || chr(10) ||
			'ID Aeropuerto de destino: ' || v_aeropuerto_destino.id_aeropuerto || chr(10) ||
			'Localidad Aeropuerto de destino: ' || v_aeropuerto_destino.localidad || chr(10) ||
			'Provincia Aeropuerto de destino: ' || v_aeropuerto_destino.provincia || chr(10) ||
			'Fecha de salida: ' || v_fecha_salida || chr(10) ||


			'Gracias por elegir CheapFlights.';

	end if;

	if p_operacion = 'check-in' then

		v_cuerpo := 'Estimado cliente,' || chr(10) ||
			'Su check-in ha sido realizado con éxito.' || chr(10) ||
			'ID de reserva: ' || p_id_reserva || chr(10) ||
			'ID de cliente: ' || p_id_cliente || chr(10) ||
			'ID de vuelo: ' || p_id_vuelo || chr(10) ||
			'Aeropuerto de origen: ' || v_aeropuerto_origen.nombre || chr(10) ||
			'ID Aeropuerto de origen: ' || v_aeropuerto_origen.id_aeropuerto || chr(10) ||
			'Localidad Aeropuerto de origen: ' || v_aeropuerto_origen.localidad || chr(10) ||
			'Provincia Aeropuerto de origen: ' || v_aeropuerto_origen.provincia || chr(10) ||
			'Aeropuerto de destino: ' || v_aeropuerto_destino.nombre || chr(10) ||
			'ID Aeropuerto de destino: ' || v_aeropuerto_destino.id_aeropuerto || chr(10) ||
			'Localidad Aeropuerto de destino: ' || v_aeropuerto_destino.localidad || chr(10) ||
			'Provincia Aeropuerto de destino: ' || v_aeropuerto_destino.provincia || chr(10) ||
			'Fecha de salida: ' || v_fecha_salida || chr(10) ||
			'Número de asiento: ' || v_nro_asiento || chr(10) ||

			'Gracias por elegir CheapFlights.';

	end if;
	
	if p_operacion = 'anulacion' then

		v_cuerpo := 'Estimado cliente,' || chr(10) ||
			'Su anulación ha sido realizada con éxito.' || chr(10) ||
			'ID de reserva: ' || p_id_reserva || chr(10) ||
			'ID de cliente: ' || p_id_cliente || chr(10) ||
			'ID de vuelo: ' || p_id_vuelo || chr(10) ||
			'Aeropuerto de origen: ' || v_aeropuerto_origen.nombre || chr(10) ||
			'ID Aeropuerto de origen: ' || v_aeropuerto_origen.id_aeropuerto || chr(10) ||
			'Localidad Aeropuerto de origen: ' || v_aeropuerto_origen.localidad || chr(10) ||
			'Provincia Aeropuerto de origen: ' || v_aeropuerto_origen.provincia || chr(10) ||
			'Aeropuerto de destino: ' || v_aeropuerto_destino.nombre || chr(10) ||
			'ID Aeropuerto de destino: ' || v_aeropuerto_destino.id_aeropuerto || chr(10) ||
			'Localidad Aeropuerto de destino: ' || v_aeropuerto_destino.localidad || chr(10) ||
			'Provincia Aeropuerto de destino: ' || v_aeropuerto_destino.provincia || chr(10) ||
			'Fecha de salida: ' || v_fecha_salida || chr(10) ||

			'Gracias por elegir CheapFlights.';

	end if;

	return v_cuerpo;
end;
$$ language plpgsql;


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
        insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
        values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'ID de reserva no valido.')
        returning id_error into v_id_error;
        return false;
    end if;

    -- 2. El estado del registro correspondiente debe ser "reservado".
    if v_reserva.estado <> 'reservado' then
        insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
		values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'Check-in ya realizado para el id de reserva.' )
		returning id_error into v_id_error;
		return false;
	end if;

	-- 3. El número de asiento debe tener un rango válido para el id del vuelo correspondiente.
	select nro_asientos_totales into v_asientos_totales from vuelo where id_vuelo = v_reserva.id_vuelo;

	if not (p_nro_asiento between 1 and v_asientos_totales) then
		insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
		values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'Número de asiento inexistente.')
		returning id_error into v_id_error;
		return false;
	end if;

	-- 4. El número de asiento no debe estar confirmado
	if exists( select 1 from reserva_pasaje
		where id_vuelo = v_reserva.id_vuelo
		and nro_asiento = p_nro_asiento
		and estado = 'confirmado') then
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

-- Envio email confirmación de check-in
create or replace function envio_email_checkin()
returns trigger as $$

declare
	v_email_cliente text;
	v_cuerpo_email text;
	v_id_email int;

begin
	v_cuerpo_email := crear_cuerpo_email(new.id_reserva, new.id_cliente, new.id_vuelo, 'check-in');
	select email into v_email_cliente from cliente where id_cliente = new.id_cliente;
	insert into envio_email(f_generacion, email_cliente, asunto, cuerpo, f_envio, estado)
	values(localtimestamp(0), v_email_cliente, 'CheapFlights - Check-in de Asiento', v_cuerpo_email, localtimestamp(0), 'confirmado')
	returning id_email into v_id_email;
	return new;

end;
$$ language plpgsql;




-- Anulación de reserva.
create or replace function anulacion_reserva(p_id_reserva int, p_id_cliente int)
returns boolean as $$
declare
  v_operacion char(10) default 'anulacion';
  v_id_error int;
  v_reserva reserva_pasaje%rowtype;
  v_asientos_totales int;

begin
	-- El id de reserva debe coincidir con el pasado por parámetro.
   select * into v_reserva from reserva_pasaje
   where id_reserva = p_id_reserva and id_cliente = p_id_cliente;

    -- 1. El id de reserva debe estar asociado a un cliente
   if not found then
     insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
     values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'ID de reserva no valido.')
     returning id_error into v_id_error;
     return false;
   end if;

    -- 2. El estado del registro correspondiente debe ser "reservado".
    if v_reserva.estado <> 'reservado' then
      insert into error(operacion, id_reserva, id_cliente, f_error, motivo)
		  values(v_operacion, p_id_reserva, p_id_cliente, localtimestamp(0), 'No es posible anular una reserva ya confirmada.' )
		  returning id_error into v_id_error;
		  return false;
	  end if;

	-- Actualización del registro.
	  update reserva_pasaje set
	    estado = 'anulado',
		  f_anulacion = localtimestamp(0)
	  where id_reserva = p_id_reserva;
	
	-- Incremento la cantidad de asientos totales.
	  select nro_asientos_totales into v_asientos_totales from vuelo where id_vuelo = v_reserva.id_vuelo;
	
	  update vuelo set
		  nro_asientos_totales = (v_asientos_totales)+1
	  where id_vuelo = v_reserva.id_vuelo;
	
	  return true;
end;
$$ language plpgsql;


-- Envio de email de anulación de reserva
create or replace function envio_email_anulacion()
returns trigger as $$
declare
  v_email_cliente text;
  v_cuerpo_email text;
  v_id_email int;

begin
	v_cuerpo_email := crear_cuerpo_email(new.id_reserva, new.id_cliente, new.id_vuelo, 'check-in');
	select email into v_email_cliente from cliente where id_cliente = new.id_cliente;
	insert into envio_email(f_generación, email_cliente, asunto, cuerpo, f_envio, estado)
	values(localtimestamp(0), v_email_cliente, 'CheapFlights - Anulación de Reserva', v_cuerpo_email, localtimestamp(0), 'anulado')
	returning id_email into v_id_email;
	return new;
end;
$$ language plpgsql;

