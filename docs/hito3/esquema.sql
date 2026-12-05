--
-- PostgreSQL database dump
--

\restrict ktRieIotMY4DO9a6sxoK5VDGOlm4NbjNFVpR6H79PoGjKXYTICZHEXGNmzLqVyz

-- Dumped from database version 16.15 (Debian 16.15-1.pgdg13+2)
-- Dumped by pg_dump version 16.15 (Debian 16.15-1.pgdg13+2)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: cola; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA cola;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: mensajes; Type: TABLE; Schema: cola; Owner: -
--

CREATE TABLE cola.mensajes (
    id bigint NOT NULL,
    tema text NOT NULL,
    cuerpo jsonb NOT NULL,
    creado_en timestamp with time zone DEFAULT now() NOT NULL,
    procesado_en timestamp with time zone
);


--
-- Name: mensajes_id_seq; Type: SEQUENCE; Schema: cola; Owner: -
--

CREATE SEQUENCE cola.mensajes_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: mensajes_id_seq; Type: SEQUENCE OWNED BY; Schema: cola; Owner: -
--

ALTER SEQUENCE cola.mensajes_id_seq OWNED BY cola.mensajes.id;


--
-- Name: categoria; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.categoria (
    id bigint NOT NULL,
    nombre text NOT NULL,
    descripcion text
);


--
-- Name: categoria_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.categoria_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: categoria_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.categoria_id_seq OWNED BY public.categoria.id;


--
-- Name: comentarios; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.comentarios (
    id bigint NOT NULL,
    usuario_id bigint NOT NULL,
    categoria_id bigint,
    texto character varying(1000) NOT NULL,
    estado text DEFAULT 'pendiente'::text NOT NULL,
    moderador_id bigint,
    creado timestamp with time zone,
    actualizado timestamp with time zone,
    eliminado timestamp with time zone
);


--
-- Name: comentarios_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.comentarios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: comentarios_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.comentarios_id_seq OWNED BY public.comentarios.id;


--
-- Name: cuenta; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cuenta (
    id bigint NOT NULL,
    login text NOT NULL,
    clave_hash text NOT NULL,
    usuario_id bigint NOT NULL
);


--
-- Name: cuenta_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.cuenta_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: cuenta_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.cuenta_id_seq OWNED BY public.cuenta.id;


--
-- Name: eventos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.eventos (
    id bigint NOT NULL,
    usuario_id bigint NOT NULL,
    origen character varying(30) NOT NULL,
    llego timestamp with time zone NOT NULL,
    registrado timestamp with time zone NOT NULL,
    operacion timestamp with time zone
);


--
-- Name: eventos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.eventos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: eventos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.eventos_id_seq OWNED BY public.eventos.id;


--
-- Name: medallas; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.medallas (
    id bigint NOT NULL,
    nombre text NOT NULL,
    puntos_minimos bigint NOT NULL,
    descripcion text
);


--
-- Name: medallas_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.medallas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: medallas_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.medallas_id_seq OWNED BY public.medallas.id;


--
-- Name: negocios; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.negocios (
    id bigint NOT NULL,
    nombre text NOT NULL,
    ruc character varying(13) NOT NULL,
    estado_pago text DEFAULT 'pago_por_verificar'::text NOT NULL,
    creado timestamp with time zone
);


--
-- Name: negocios_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.negocios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: negocios_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.negocios_id_seq OWNED BY public.negocios.id;


--
-- Name: puntos; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.puntos (
    id bigint NOT NULL,
    usuario_id bigint NOT NULL,
    comentario_id bigint,
    cantidad bigint NOT NULL,
    motivo text NOT NULL,
    creado timestamp with time zone
);


--
-- Name: puntos_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.puntos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: puntos_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.puntos_id_seq OWNED BY public.puntos.id;


--
-- Name: solicitudes_pago; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.solicitudes_pago (
    id bigint NOT NULL,
    comentario_id bigint NOT NULL,
    clave text NOT NULL,
    monto bigint NOT NULL,
    cupon text DEFAULT ''::text NOT NULL,
    estado text NOT NULL,
    monto_cobrado bigint DEFAULT 0 NOT NULL,
    motivo text DEFAULT ''::text NOT NULL,
    creada timestamp with time zone NOT NULL
);


--
-- Name: solicitudes_pago_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.solicitudes_pago_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: solicitudes_pago_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.solicitudes_pago_id_seq OWNED BY public.solicitudes_pago.id;


--
-- Name: usuario_medallas; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.usuario_medallas (
    id bigint NOT NULL,
    usuario_id bigint NOT NULL,
    medalla_id bigint NOT NULL,
    comentario_id bigint,
    otorgada timestamp with time zone
);


--
-- Name: usuario_medallas_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.usuario_medallas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: usuario_medallas_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.usuario_medallas_id_seq OWNED BY public.usuario_medallas.id;


--
-- Name: usuarios; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.usuarios (
    id bigint NOT NULL,
    negocio_id bigint NOT NULL,
    nombre text NOT NULL,
    correo text NOT NULL,
    rol text DEFAULT 'miembro'::text NOT NULL,
    reputacion bigint DEFAULT 0 NOT NULL,
    creado timestamp with time zone,
    origen character varying(30) DEFAULT 'directo'::character varying NOT NULL,
    acepta_contacto boolean DEFAULT false NOT NULL
);


--
-- Name: usuarios_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.usuarios_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: usuarios_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.usuarios_id_seq OWNED BY public.usuarios.id;


--
-- Name: mensajes id; Type: DEFAULT; Schema: cola; Owner: -
--

ALTER TABLE ONLY cola.mensajes ALTER COLUMN id SET DEFAULT nextval('cola.mensajes_id_seq'::regclass);


--
-- Name: categoria id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categoria ALTER COLUMN id SET DEFAULT nextval('public.categoria_id_seq'::regclass);


--
-- Name: comentarios id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comentarios ALTER COLUMN id SET DEFAULT nextval('public.comentarios_id_seq'::regclass);


--
-- Name: cuenta id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta ALTER COLUMN id SET DEFAULT nextval('public.cuenta_id_seq'::regclass);


--
-- Name: eventos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos ALTER COLUMN id SET DEFAULT nextval('public.eventos_id_seq'::regclass);


--
-- Name: medallas id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.medallas ALTER COLUMN id SET DEFAULT nextval('public.medallas_id_seq'::regclass);


--
-- Name: negocios id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.negocios ALTER COLUMN id SET DEFAULT nextval('public.negocios_id_seq'::regclass);


--
-- Name: puntos id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.puntos ALTER COLUMN id SET DEFAULT nextval('public.puntos_id_seq'::regclass);


--
-- Name: solicitudes_pago id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.solicitudes_pago ALTER COLUMN id SET DEFAULT nextval('public.solicitudes_pago_id_seq'::regclass);


--
-- Name: usuario_medallas id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usuario_medallas ALTER COLUMN id SET DEFAULT nextval('public.usuario_medallas_id_seq'::regclass);


--
-- Name: usuarios id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usuarios ALTER COLUMN id SET DEFAULT nextval('public.usuarios_id_seq'::regclass);


--
-- Name: mensajes mensajes_pkey; Type: CONSTRAINT; Schema: cola; Owner: -
--

ALTER TABLE ONLY cola.mensajes
    ADD CONSTRAINT mensajes_pkey PRIMARY KEY (id);


--
-- Name: categoria categoria_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.categoria
    ADD CONSTRAINT categoria_pkey PRIMARY KEY (id);


--
-- Name: comentarios comentarios_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT comentarios_pkey PRIMARY KEY (id);


--
-- Name: cuenta cuenta_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta
    ADD CONSTRAINT cuenta_pkey PRIMARY KEY (id);


--
-- Name: eventos eventos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.eventos
    ADD CONSTRAINT eventos_pkey PRIMARY KEY (id);


--
-- Name: medallas medallas_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.medallas
    ADD CONSTRAINT medallas_pkey PRIMARY KEY (id);


--
-- Name: negocios negocios_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.negocios
    ADD CONSTRAINT negocios_pkey PRIMARY KEY (id);


--
-- Name: puntos puntos_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.puntos
    ADD CONSTRAINT puntos_pkey PRIMARY KEY (id);


--
-- Name: solicitudes_pago solicitudes_pago_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.solicitudes_pago
    ADD CONSTRAINT solicitudes_pago_pkey PRIMARY KEY (id);


--
-- Name: usuario_medallas usuario_medallas_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usuario_medallas
    ADD CONSTRAINT usuario_medallas_pkey PRIMARY KEY (id);


--
-- Name: usuarios usuarios_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_pkey PRIMARY KEY (id);


--
-- Name: mensajes_pendientes; Type: INDEX; Schema: cola; Owner: -
--

CREATE INDEX mensajes_pendientes ON cola.mensajes USING btree (tema, id) WHERE (procesado_en IS NULL);


--
-- Name: idx_categoria_nombre; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_categoria_nombre ON public.categoria USING btree (nombre);


--
-- Name: idx_comentarios_categoria_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_comentarios_categoria_id ON public.comentarios USING btree (categoria_id);


--
-- Name: idx_comentarios_eliminado; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_comentarios_eliminado ON public.comentarios USING btree (eliminado);


--
-- Name: idx_comentarios_estado; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_comentarios_estado ON public.comentarios USING btree (estado);


--
-- Name: idx_comentarios_usuario_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_comentarios_usuario_id ON public.comentarios USING btree (usuario_id);


--
-- Name: idx_cuenta_login; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_cuenta_login ON public.cuenta USING btree (login);


--
-- Name: idx_cuenta_usuario_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_cuenta_usuario_id ON public.cuenta USING btree (usuario_id);


--
-- Name: idx_eventos_origen; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_eventos_origen ON public.eventos USING btree (origen);


--
-- Name: idx_eventos_usuario_id; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_eventos_usuario_id ON public.eventos USING btree (usuario_id);


--
-- Name: idx_medallas_nombre; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_medallas_nombre ON public.medallas USING btree (nombre);


--
-- Name: idx_negocios_ruc; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_negocios_ruc ON public.negocios USING btree (ruc);


--
-- Name: idx_puntos_comentario_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_puntos_comentario_id ON public.puntos USING btree (comentario_id);


--
-- Name: idx_puntos_usuario_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_puntos_usuario_id ON public.puntos USING btree (usuario_id);


--
-- Name: idx_solicitudes_pago_clave; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_solicitudes_pago_clave ON public.solicitudes_pago USING btree (clave);


--
-- Name: idx_solicitudes_pago_comentario_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_solicitudes_pago_comentario_id ON public.solicitudes_pago USING btree (comentario_id);


--
-- Name: idx_solicitudes_pago_estado; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_solicitudes_pago_estado ON public.solicitudes_pago USING btree (estado);


--
-- Name: idx_usuario_medalla; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_usuario_medalla ON public.usuario_medallas USING btree (usuario_id, medalla_id);


--
-- Name: idx_usuarios_correo; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_usuarios_correo ON public.usuarios USING btree (correo);


--
-- Name: idx_usuarios_negocio_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_usuarios_negocio_id ON public.usuarios USING btree (negocio_id);


--
-- Name: comentarios fk_categoria_comentarios; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT fk_categoria_comentarios FOREIGN KEY (categoria_id) REFERENCES public.categoria(id);


--
-- Name: cuenta fk_cuenta_persona; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cuenta
    ADD CONSTRAINT fk_cuenta_persona FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id);


--
-- Name: usuarios fk_negocios_usuarios; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT fk_negocios_usuarios FOREIGN KEY (negocio_id) REFERENCES public.negocios(id);


--
-- Name: usuario_medallas fk_usuario_medallas_medalla; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usuario_medallas
    ADD CONSTRAINT fk_usuario_medallas_medalla FOREIGN KEY (medalla_id) REFERENCES public.medallas(id);


--
-- Name: comentarios fk_usuarios_comentarios; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT fk_usuarios_comentarios FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id);


--
-- Name: usuario_medallas fk_usuarios_medallas; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.usuario_medallas
    ADD CONSTRAINT fk_usuarios_medallas FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id);


--
-- Name: puntos fk_usuarios_puntos; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.puntos
    ADD CONSTRAINT fk_usuarios_puntos FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id);


--
-- Name: SCHEMA cola; Type: ACL; Schema: -; Owner: -
--

GRANT USAGE ON SCHEMA cola TO comunitario_api;
GRANT USAGE ON SCHEMA cola TO pagos_cola;


--
-- Name: TABLE mensajes; Type: ACL; Schema: cola; Owner: -
--

GRANT SELECT,INSERT,UPDATE ON TABLE cola.mensajes TO comunitario_api;
GRANT SELECT,INSERT,UPDATE ON TABLE cola.mensajes TO pagos_cola;


--
-- Name: SEQUENCE mensajes_id_seq; Type: ACL; Schema: cola; Owner: -
--

GRANT USAGE ON SEQUENCE cola.mensajes_id_seq TO comunitario_api;
GRANT USAGE ON SEQUENCE cola.mensajes_id_seq TO pagos_cola;


--
-- Name: TABLE categoria; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT ON TABLE public.categoria TO comunitario_api;


--
-- Name: SEQUENCE categoria_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.categoria_id_seq TO comunitario_api;


--
-- Name: TABLE comentarios; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,DELETE,UPDATE ON TABLE public.comentarios TO comunitario_api;


--
-- Name: SEQUENCE comentarios_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.comentarios_id_seq TO comunitario_api;


--
-- Name: TABLE cuenta; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT ON TABLE public.cuenta TO comunitario_api;


--
-- Name: SEQUENCE cuenta_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.cuenta_id_seq TO comunitario_api;


--
-- Name: TABLE eventos; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,UPDATE ON TABLE public.eventos TO comunitario_api;


--
-- Name: SEQUENCE eventos_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.eventos_id_seq TO comunitario_api;


--
-- Name: TABLE medallas; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT ON TABLE public.medallas TO comunitario_api;


--
-- Name: SEQUENCE medallas_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.medallas_id_seq TO comunitario_api;


--
-- Name: TABLE negocios; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT ON TABLE public.negocios TO comunitario_api;


--
-- Name: SEQUENCE negocios_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.negocios_id_seq TO comunitario_api;


--
-- Name: TABLE puntos; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT ON TABLE public.puntos TO comunitario_api;


--
-- Name: SEQUENCE puntos_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.puntos_id_seq TO comunitario_api;


--
-- Name: TABLE solicitudes_pago; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,UPDATE ON TABLE public.solicitudes_pago TO comunitario_api;


--
-- Name: SEQUENCE solicitudes_pago_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.solicitudes_pago_id_seq TO comunitario_api;


--
-- Name: TABLE usuario_medallas; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT ON TABLE public.usuario_medallas TO comunitario_api;


--
-- Name: SEQUENCE usuario_medallas_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.usuario_medallas_id_seq TO comunitario_api;


--
-- Name: TABLE usuarios; Type: ACL; Schema: public; Owner: -
--

GRANT SELECT,INSERT,UPDATE ON TABLE public.usuarios TO comunitario_api;


--
-- Name: SEQUENCE usuarios_id_seq; Type: ACL; Schema: public; Owner: -
--

GRANT USAGE ON SEQUENCE public.usuarios_id_seq TO comunitario_api;


--
-- PostgreSQL database dump complete
--

\unrestrict ktRieIotMY4DO9a6sxoK5VDGOlm4NbjNFVpR6H79PoGjKXYTICZHEXGNmzLqVyz


-- ============================================================
-- BASE "pagos" (servicio de pagos, independiente de la API)
-- ============================================================

--
-- PostgreSQL database dump
--

\restrict 1zDHVtabsb3qOXhkdBb9E35cYyR5doO8Us9OlLu7HTlDNgI0sEfq4W01Y69voSg

-- Dumped from database version 16.15 (Debian 16.15-1.pgdg13+2)
-- Dumped by pg_dump version 16.15 (Debian 16.15-1.pgdg13+2)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: cobros; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cobros (
    clave text NOT NULL,
    comentario_id bigint NOT NULL,
    monto integer NOT NULL,
    cupon text DEFAULT ''::text NOT NULL,
    monto_cobrado integer NOT NULL,
    tarjeta_final text NOT NULL,
    estado text NOT NULL,
    motivo text DEFAULT ''::text NOT NULL,
    creado_en timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT cobros_estado_check CHECK ((estado = ANY (ARRAY['procesando'::text, 'aprobado'::text, 'rechazado'::text]))),
    CONSTRAINT cobros_monto_check CHECK ((monto > 0))
);


--
-- Name: cupones; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cupones (
    codigo text NOT NULL,
    descuento integer NOT NULL,
    activo boolean DEFAULT true NOT NULL,
    CONSTRAINT cupones_descuento_check CHECK (((descuento >= 1) AND (descuento <= 100)))
);


--
-- Name: cobros cobros_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cobros
    ADD CONSTRAINT cobros_pkey PRIMARY KEY (clave);


--
-- Name: cupones cupones_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cupones
    ADD CONSTRAINT cupones_pkey PRIMARY KEY (codigo);


--
-- PostgreSQL database dump complete
--

\unrestrict 1zDHVtabsb3qOXhkdBb9E35cYyR5doO8Us9OlLu7HTlDNgI0sEfq4W01Y69voSg

