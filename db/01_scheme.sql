--
-- PostgreSQL database dump
--

\restrict I64mBR4TdKqlMi4ueMnki6Ol77wNDJKFOZvPkwUBevVgBKcJ9NLf1bxgyakf17V

-- Dumped from database version 16.10
-- Dumped by pg_dump version 16.10

-- Started on 2025-10-28 22:16:57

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
-- TOC entry 2 (class 3079 OID 16400)
-- Name: uuid-ossp; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS "uuid-ossp" WITH SCHEMA public;


--
-- TOC entry 5012 (class 0 OID 0)
-- Dependencies: 2
-- Name: EXTENSION "uuid-ossp"; Type: COMMENT; Schema: -; Owner: 
--

COMMENT ON EXTENSION "uuid-ossp" IS 'generate universally unique identifiers (UUIDs)';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- TOC entry 222 (class 1259 OID 16518)
-- Name: comentarios; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.comentarios (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    autor_id uuid NOT NULL,
    cuerpo text NOT NULL,
    lugar_id uuid,
    itinerario_id uuid,
    experiencia_id uuid,
    creado_en timestamp without time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_comentario_un_objetivo CHECK ((((((lugar_id IS NOT NULL))::integer + ((itinerario_id IS NOT NULL))::integer) + ((experiencia_id IS NOT NULL))::integer) = 1))
);


ALTER TABLE public.comentarios OWNER TO postgres;

--
-- TOC entry 225 (class 1259 OID 16604)
-- Name: contact_messages; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.contact_messages (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    nombre character varying(120) NOT NULL,
    email character varying(160) NOT NULL,
    asunto character varying(180),
    mensaje text NOT NULL,
    acepto_politica boolean DEFAULT false NOT NULL,
    creado_en timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.contact_messages OWNER TO postgres;

--
-- TOC entry 224 (class 1259 OID 16581)
-- Name: destacados; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.destacados (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    lugar_id uuid,
    itinerario_id uuid,
    experiencia_id uuid,
    motivo character varying(150),
    inicia_en timestamp without time zone,
    termina_en timestamp without time zone,
    rank integer DEFAULT 100,
    CONSTRAINT chk_dest_un_objetivo CHECK ((((((lugar_id IS NOT NULL))::integer + ((itinerario_id IS NOT NULL))::integer) + ((experiencia_id IS NOT NULL))::integer) = 1))
);


ALTER TABLE public.destacados OWNER TO postgres;

--
-- TOC entry 218 (class 1259 OID 16440)
-- Name: experiencias; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.experiencias (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    autor_id uuid NOT NULL,
    imagen_url text,
    texto text,
    lugar_id uuid,
    lat numeric(9,6),
    lng numeric(9,6),
    creado_en timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.experiencias OWNER TO postgres;

--
-- TOC entry 223 (class 1259 OID 16551)
-- Name: favoritos; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.favoritos (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    usuario_id uuid NOT NULL,
    lugar_id uuid,
    itinerario_id uuid,
    experiencia_id uuid,
    creado_en timestamp without time zone DEFAULT now() NOT NULL,
    CONSTRAINT chk_fav_un_objetivo CHECK ((((((lugar_id IS NOT NULL))::integer + ((itinerario_id IS NOT NULL))::integer) + ((experiencia_id IS NOT NULL))::integer) = 1))
);


ALTER TABLE public.favoritos OWNER TO postgres;

--
-- TOC entry 220 (class 1259 OID 16477)
-- Name: itinerarios; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.itinerarios (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    titulo character varying(180) NOT NULL,
    descripcion text,
    dias integer NOT NULL,
    autor_id uuid NOT NULL,
    presupuesto_nivel text,
    dificultad text,
    categoria text[],
    creado_en timestamp without time zone DEFAULT now() NOT NULL,
    CONSTRAINT itinerarios_dias_check CHECK ((dias > 0)),
    CONSTRAINT itinerarios_dificultad_check CHECK ((dificultad = ANY (ARRAY['Beginner'::text, 'Intermedio'::text, 'Avanzado'::text]))),
    CONSTRAINT itinerarios_presupuesto_nivel_check CHECK ((presupuesto_nivel = ANY (ARRAY['$'::text, '$$'::text, '$$$'::text])))
);


ALTER TABLE public.itinerarios OWNER TO postgres;

--
-- TOC entry 219 (class 1259 OID 16461)
-- Name: likes_experiencia; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.likes_experiencia (
    usuario_id uuid NOT NULL,
    experiencia_id uuid NOT NULL,
    creado_en timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.likes_experiencia OWNER TO postgres;

--
-- TOC entry 217 (class 1259 OID 16424)
-- Name: lugares; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.lugares (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    nombre character varying(150) NOT NULL,
    pais character varying(80) NOT NULL,
    descripcion text,
    etiquetas text[],
    lat numeric(9,6) NOT NULL,
    lng numeric(9,6) NOT NULL,
    foto_url text,
    creado_por uuid NOT NULL,
    creado_en timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.lugares OWNER TO postgres;

--
-- TOC entry 221 (class 1259 OID 16498)
-- Name: pasos_itinerario; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.pasos_itinerario (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    itinerario_id uuid NOT NULL,
    orden integer NOT NULL,
    nota text,
    lat numeric(9,6),
    lng numeric(9,6),
    lugar_id uuid,
    CONSTRAINT pasos_itinerario_orden_check CHECK ((orden > 0))
);


ALTER TABLE public.pasos_itinerario OWNER TO postgres;

--
-- TOC entry 216 (class 1259 OID 16413)
-- Name: usuarios; Type: TABLE; Schema: public; Owner: postgres
--

CREATE TABLE public.usuarios (
    id uuid DEFAULT public.uuid_generate_v4() NOT NULL,
    nombre character varying(120) NOT NULL,
    email character varying(160) NOT NULL,
    password_hash text,
    creado_en timestamp without time zone DEFAULT now() NOT NULL
);


ALTER TABLE public.usuarios OWNER TO postgres;

--
-- TOC entry 4832 (class 2606 OID 16527)
-- Name: comentarios comentarios_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT comentarios_pkey PRIMARY KEY (id);


--
-- TOC entry 4843 (class 2606 OID 16613)
-- Name: contact_messages contact_messages_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.contact_messages
    ADD CONSTRAINT contact_messages_pkey PRIMARY KEY (id);


--
-- TOC entry 4841 (class 2606 OID 16588)
-- Name: destacados destacados_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.destacados
    ADD CONSTRAINT destacados_pkey PRIMARY KEY (id);


--
-- TOC entry 4817 (class 2606 OID 16448)
-- Name: experiencias experiencias_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.experiencias
    ADD CONSTRAINT experiencias_pkey PRIMARY KEY (id);


--
-- TOC entry 4837 (class 2606 OID 16558)
-- Name: favoritos favoritos_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.favoritos
    ADD CONSTRAINT favoritos_pkey PRIMARY KEY (id);


--
-- TOC entry 4827 (class 2606 OID 16488)
-- Name: itinerarios itinerarios_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.itinerarios
    ADD CONSTRAINT itinerarios_pkey PRIMARY KEY (id);


--
-- TOC entry 4815 (class 2606 OID 16432)
-- Name: lugares lugares_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.lugares
    ADD CONSTRAINT lugares_pkey PRIMARY KEY (id);


--
-- TOC entry 4829 (class 2606 OID 16506)
-- Name: pasos_itinerario pasos_itinerario_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pasos_itinerario
    ADD CONSTRAINT pasos_itinerario_pkey PRIMARY KEY (id);


--
-- TOC entry 4821 (class 2606 OID 16466)
-- Name: likes_experiencia pk_likes; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.likes_experiencia
    ADD CONSTRAINT pk_likes PRIMARY KEY (usuario_id, experiencia_id);


--
-- TOC entry 4809 (class 2606 OID 16423)
-- Name: usuarios usuarios_email_key; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_email_key UNIQUE (email);


--
-- TOC entry 4811 (class 2606 OID 16421)
-- Name: usuarios usuarios_pkey; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.usuarios
    ADD CONSTRAINT usuarios_pkey PRIMARY KEY (id);


--
-- TOC entry 4839 (class 2606 OID 16560)
-- Name: favoritos ux_fav_unico; Type: CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.favoritos
    ADD CONSTRAINT ux_fav_unico UNIQUE (usuario_id, lugar_id, itinerario_id, experiencia_id);


--
-- TOC entry 4833 (class 1259 OID 16550)
-- Name: idx_com_experiencia; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_com_experiencia ON public.comentarios USING btree (experiencia_id);


--
-- TOC entry 4834 (class 1259 OID 16549)
-- Name: idx_com_itinerario; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_com_itinerario ON public.comentarios USING btree (itinerario_id);


--
-- TOC entry 4835 (class 1259 OID 16548)
-- Name: idx_com_lugar; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_com_lugar ON public.comentarios USING btree (lugar_id);


--
-- TOC entry 4818 (class 1259 OID 16459)
-- Name: idx_experiencias_autor; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_experiencias_autor ON public.experiencias USING btree (autor_id);


--
-- TOC entry 4819 (class 1259 OID 16460)
-- Name: idx_experiencias_lugar; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_experiencias_lugar ON public.experiencias USING btree (lugar_id);


--
-- TOC entry 4822 (class 1259 OID 16494)
-- Name: idx_itin_autor; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_itin_autor ON public.itinerarios USING btree (autor_id);


--
-- TOC entry 4823 (class 1259 OID 16497)
-- Name: idx_itin_categoria; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_itin_categoria ON public.itinerarios USING gin (categoria);


--
-- TOC entry 4824 (class 1259 OID 16496)
-- Name: idx_itin_dificultad; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_itin_dificultad ON public.itinerarios USING btree (dificultad);


--
-- TOC entry 4825 (class 1259 OID 16495)
-- Name: idx_itin_presupuesto; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_itin_presupuesto ON public.itinerarios USING btree (presupuesto_nivel);


--
-- TOC entry 4812 (class 1259 OID 16438)
-- Name: idx_lugares_geo; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_lugares_geo ON public.lugares USING btree (lat, lng);


--
-- TOC entry 4813 (class 1259 OID 16439)
-- Name: idx_lugares_tags; Type: INDEX; Schema: public; Owner: postgres
--

CREATE INDEX idx_lugares_tags ON public.lugares USING gin (etiquetas);


--
-- TOC entry 4830 (class 1259 OID 16517)
-- Name: ux_pasos_orden; Type: INDEX; Schema: public; Owner: postgres
--

CREATE UNIQUE INDEX ux_pasos_orden ON public.pasos_itinerario USING btree (itinerario_id, orden);


--
-- TOC entry 4852 (class 2606 OID 16528)
-- Name: comentarios comentarios_autor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT comentarios_autor_id_fkey FOREIGN KEY (autor_id) REFERENCES public.usuarios(id) ON DELETE CASCADE;


--
-- TOC entry 4853 (class 2606 OID 16543)
-- Name: comentarios comentarios_experiencia_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT comentarios_experiencia_id_fkey FOREIGN KEY (experiencia_id) REFERENCES public.experiencias(id) ON DELETE CASCADE;


--
-- TOC entry 4854 (class 2606 OID 16538)
-- Name: comentarios comentarios_itinerario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT comentarios_itinerario_id_fkey FOREIGN KEY (itinerario_id) REFERENCES public.itinerarios(id) ON DELETE CASCADE;


--
-- TOC entry 4855 (class 2606 OID 16533)
-- Name: comentarios comentarios_lugar_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.comentarios
    ADD CONSTRAINT comentarios_lugar_id_fkey FOREIGN KEY (lugar_id) REFERENCES public.lugares(id) ON DELETE CASCADE;


--
-- TOC entry 4860 (class 2606 OID 16599)
-- Name: destacados destacados_experiencia_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.destacados
    ADD CONSTRAINT destacados_experiencia_id_fkey FOREIGN KEY (experiencia_id) REFERENCES public.experiencias(id) ON DELETE CASCADE;


--
-- TOC entry 4861 (class 2606 OID 16594)
-- Name: destacados destacados_itinerario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.destacados
    ADD CONSTRAINT destacados_itinerario_id_fkey FOREIGN KEY (itinerario_id) REFERENCES public.itinerarios(id) ON DELETE CASCADE;


--
-- TOC entry 4862 (class 2606 OID 16589)
-- Name: destacados destacados_lugar_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.destacados
    ADD CONSTRAINT destacados_lugar_id_fkey FOREIGN KEY (lugar_id) REFERENCES public.lugares(id) ON DELETE CASCADE;


--
-- TOC entry 4845 (class 2606 OID 16449)
-- Name: experiencias experiencias_autor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.experiencias
    ADD CONSTRAINT experiencias_autor_id_fkey FOREIGN KEY (autor_id) REFERENCES public.usuarios(id) ON DELETE CASCADE;


--
-- TOC entry 4846 (class 2606 OID 16454)
-- Name: experiencias experiencias_lugar_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.experiencias
    ADD CONSTRAINT experiencias_lugar_id_fkey FOREIGN KEY (lugar_id) REFERENCES public.lugares(id) ON DELETE SET NULL;


--
-- TOC entry 4856 (class 2606 OID 16576)
-- Name: favoritos favoritos_experiencia_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.favoritos
    ADD CONSTRAINT favoritos_experiencia_id_fkey FOREIGN KEY (experiencia_id) REFERENCES public.experiencias(id) ON DELETE CASCADE;


--
-- TOC entry 4857 (class 2606 OID 16571)
-- Name: favoritos favoritos_itinerario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.favoritos
    ADD CONSTRAINT favoritos_itinerario_id_fkey FOREIGN KEY (itinerario_id) REFERENCES public.itinerarios(id) ON DELETE CASCADE;


--
-- TOC entry 4858 (class 2606 OID 16566)
-- Name: favoritos favoritos_lugar_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.favoritos
    ADD CONSTRAINT favoritos_lugar_id_fkey FOREIGN KEY (lugar_id) REFERENCES public.lugares(id) ON DELETE CASCADE;


--
-- TOC entry 4859 (class 2606 OID 16561)
-- Name: favoritos favoritos_usuario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.favoritos
    ADD CONSTRAINT favoritos_usuario_id_fkey FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id) ON DELETE CASCADE;


--
-- TOC entry 4849 (class 2606 OID 16489)
-- Name: itinerarios itinerarios_autor_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.itinerarios
    ADD CONSTRAINT itinerarios_autor_id_fkey FOREIGN KEY (autor_id) REFERENCES public.usuarios(id) ON DELETE CASCADE;


--
-- TOC entry 4847 (class 2606 OID 16472)
-- Name: likes_experiencia likes_experiencia_experiencia_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.likes_experiencia
    ADD CONSTRAINT likes_experiencia_experiencia_id_fkey FOREIGN KEY (experiencia_id) REFERENCES public.experiencias(id) ON DELETE CASCADE;


--
-- TOC entry 4848 (class 2606 OID 16467)
-- Name: likes_experiencia likes_experiencia_usuario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.likes_experiencia
    ADD CONSTRAINT likes_experiencia_usuario_id_fkey FOREIGN KEY (usuario_id) REFERENCES public.usuarios(id) ON DELETE CASCADE;


--
-- TOC entry 4844 (class 2606 OID 16433)
-- Name: lugares lugares_creado_por_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.lugares
    ADD CONSTRAINT lugares_creado_por_fkey FOREIGN KEY (creado_por) REFERENCES public.usuarios(id) ON DELETE RESTRICT;


--
-- TOC entry 4850 (class 2606 OID 16507)
-- Name: pasos_itinerario pasos_itinerario_itinerario_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pasos_itinerario
    ADD CONSTRAINT pasos_itinerario_itinerario_id_fkey FOREIGN KEY (itinerario_id) REFERENCES public.itinerarios(id) ON DELETE CASCADE;


--
-- TOC entry 4851 (class 2606 OID 16512)
-- Name: pasos_itinerario pasos_itinerario_lugar_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: postgres
--

ALTER TABLE ONLY public.pasos_itinerario
    ADD CONSTRAINT pasos_itinerario_lugar_id_fkey FOREIGN KEY (lugar_id) REFERENCES public.lugares(id) ON DELETE SET NULL;


--
-- TOC entry 5011 (class 0 OID 0)
-- Dependencies: 6
-- Name: SCHEMA public; Type: ACL; Schema: -; Owner: pg_database_owner
--

REVOKE USAGE ON SCHEMA public FROM PUBLIC;
GRANT ALL ON SCHEMA public TO voyager_user;
GRANT USAGE ON SCHEMA public TO voyager_app;


--
-- TOC entry 2084 (class 826 OID 16412)
-- Name: DEFAULT PRIVILEGES FOR TABLES; Type: DEFAULT ACL; Schema: public; Owner: voyager_user
--

ALTER DEFAULT PRIVILEGES FOR ROLE voyager_user IN SCHEMA public GRANT SELECT,INSERT,DELETE,UPDATE ON TABLES TO voyager_app;


-- Completed on 2025-10-28 22:16:57

--
-- PostgreSQL database dump complete
--

\unrestrict I64mBR4TdKqlMi4ueMnki6Ol77wNDJKFOZvPkwUBevVgBKcJ9NLf1bxgyakf17V

