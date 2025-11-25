--
-- PostgreSQL database dump
--

\restrict L0PNpIgrginczqlYP7Ib8EWLl9L8m9gdigXgTqWGvCFBSNV4HR5daSTpvZtmD8Y

-- Dumped from database version 16.10
-- Dumped by pg_dump version 16.10

-- Started on 2025-10-28 22:17:50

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
-- TOC entry 4980 (class 0 OID 16413)
-- Dependencies: 216
-- Data for Name: usuarios; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.usuarios VALUES ('4fd4c43f-1586-4038-b5b4-509c7ec8415d', 'Ricardo Zerón', 'ricardo@example.com', 'hash_demo', '2025-10-28 21:51:44.283107');
INSERT INTO public.usuarios VALUES ('7fb02726-3e67-475a-a3c3-09f83c4159aa', 'Santi', 'santi@example.com', 'hash_demo', '2025-10-28 21:51:44.283107');


--
-- TOC entry 4981 (class 0 OID 16424)
-- Dependencies: 217
-- Data for Name: lugares; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.lugares VALUES ('7f3f61e4-f622-4a6f-bbf5-ef4be365de0a', 'Kyoto', 'Japan', NULL, '{City,Culture}', 35.011600, 135.768100, NULL, '4fd4c43f-1586-4038-b5b4-509c7ec8415d', '2025-10-28 21:51:56.006454');
INSERT INTO public.lugares VALUES ('94c23ad7-7f2a-4845-bf85-c2f9c7870079', 'Tulum', 'Mexico', NULL, '{Beach,Ruins}', 20.211400, -87.465400, NULL, '4fd4c43f-1586-4038-b5b4-509c7ec8415d', '2025-10-28 21:51:56.006454');
INSERT INTO public.lugares VALUES ('b86ff7c3-49d0-4fbb-9d85-07816d425e46', 'Paris', 'France', NULL, '{City,Scenic}', 48.856600, 2.352200, NULL, '4fd4c43f-1586-4038-b5b4-509c7ec8415d', '2025-10-28 21:51:56.006454');


--
-- TOC entry 4982 (class 0 OID 16440)
-- Dependencies: 218
-- Data for Name: experiencias; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.experiencias VALUES ('cbf19d69-a53e-4d15-b154-3d2d8eb31eab', '4fd4c43f-1586-4038-b5b4-509c7ec8415d', 'https://example.com/kyoto1.jpg', 'Amanecer en Fushimi Inari', '7f3f61e4-f622-4a6f-bbf5-ef4be365de0a', NULL, NULL, '2025-10-28 21:52:13.717593');
INSERT INTO public.experiencias VALUES ('e7c86961-eeab-45b5-b6d0-669d2a669ea3', '7fb02726-3e67-475a-a3c3-09f83c4159aa', 'https://example.com/kyoto2.jpg', 'Atardecer en Kiyomizu-dera', '7f3f61e4-f622-4a6f-bbf5-ef4be365de0a', NULL, NULL, '2025-10-28 21:52:13.717593');
INSERT INTO public.experiencias VALUES ('e43dd299-f0a9-4a75-9942-371cd713c83f', '4fd4c43f-1586-4038-b5b4-509c7ec8415d', 'https://example.com/tulum1.jpg', 'Ruinas frente al mar', '94c23ad7-7f2a-4845-bf85-c2f9c7870079', NULL, NULL, '2025-10-28 21:52:13.717593');


--
-- TOC entry 4984 (class 0 OID 16477)
-- Dependencies: 220
-- Data for Name: itinerarios; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.itinerarios VALUES ('5998d6d7-d213-48c3-9e7e-d2ad4ac0aa93', 'W Trek — Torres del Paine', 'Patagonia loop', 5, '4fd4c43f-1586-4038-b5b4-509c7ec8415d', '$$$', 'Intermedio', '{Hike,Nature,Scenic}', '2025-10-28 21:52:32.557706');
INSERT INTO public.itinerarios VALUES ('ddb78eb3-fcf4-4f53-8565-dd372626cfef', 'Inca Trail to Machu Picchu', 'Camino clásico', 4, '4fd4c43f-1586-4038-b5b4-509c7ec8415d', '$$', 'Intermedio', '{Hike,Culture,Camping}', '2025-10-28 21:52:32.557706');
INSERT INTO public.itinerarios VALUES ('281a9b3f-e610-4c4a-8288-5a1b34537253', 'Trolltunga day hike', 'Norway viewpoint', 1, '7fb02726-3e67-475a-a3c3-09f83c4159aa', '$', 'Avanzado', '{Hike,Alpine,Viewpoints}', '2025-10-28 21:52:32.557706');


--
-- TOC entry 4986 (class 0 OID 16518)
-- Dependencies: 222
-- Data for Name: comentarios; Type: TABLE DATA; Schema: public; Owner: postgres
--



--
-- TOC entry 4989 (class 0 OID 16604)
-- Dependencies: 225
-- Data for Name: contact_messages; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.contact_messages VALUES ('f472c19f-48f3-4e19-b5f5-6bb50b677ddf', 'Ricardo', 'ricardo@example.com', 'Hola', 'Solo una prueba de contacto', true, '2025-10-28 21:52:49.588645');


--
-- TOC entry 4988 (class 0 OID 16581)
-- Dependencies: 224
-- Data for Name: destacados; Type: TABLE DATA; Schema: public; Owner: postgres
--



--
-- TOC entry 4987 (class 0 OID 16551)
-- Dependencies: 223
-- Data for Name: favoritos; Type: TABLE DATA; Schema: public; Owner: postgres
--



--
-- TOC entry 4983 (class 0 OID 16461)
-- Dependencies: 219
-- Data for Name: likes_experiencia; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.likes_experiencia VALUES ('4fd4c43f-1586-4038-b5b4-509c7ec8415d', 'cbf19d69-a53e-4d15-b154-3d2d8eb31eab', '2025-10-28 21:52:24.802568');


--
-- TOC entry 4985 (class 0 OID 16498)
-- Dependencies: 221
-- Data for Name: pasos_itinerario; Type: TABLE DATA; Schema: public; Owner: postgres
--

INSERT INTO public.pasos_itinerario VALUES ('c168edb0-3264-4a94-a52a-60b62b811b46', '5998d6d7-d213-48c3-9e7e-d2ad4ac0aa93', 1, 'Puerto Natales → Paine Grande', -51.730000, -72.505000, NULL);
INSERT INTO public.pasos_itinerario VALUES ('d8bb9df0-5d63-42d4-b135-10db88b66a18', '5998d6d7-d213-48c3-9e7e-d2ad4ac0aa93', 2, 'Valle Francés', -51.069000, -73.101000, NULL);
INSERT INTO public.pasos_itinerario VALUES ('ce1f578c-03b1-4638-b597-0a5a80e13568', '5998d6d7-d213-48c3-9e7e-d2ad4ac0aa93', 3, 'Paine Grande → Cuernos', -51.049000, -73.079000, NULL);
INSERT INTO public.pasos_itinerario VALUES ('a896a96e-494a-4171-8f17-2860e906af30', '5998d6d7-d213-48c3-9e7e-d2ad4ac0aa93', 4, 'Ascenso a Base Torres', -50.999000, -72.998000, NULL);
INSERT INTO public.pasos_itinerario VALUES ('52e5b011-4121-49fb-bcf4-9f96f5f61323', '5998d6d7-d213-48c3-9e7e-d2ad4ac0aa93', 5, 'Amanecer en Base y retorno', -50.999000, -72.998000, NULL);


-- Completed on 2025-10-28 22:17:50

--
-- PostgreSQL database dump complete
--

\unrestrict L0PNpIgrginczqlYP7Ib8EWLl9L8m9gdigXgTqWGvCFBSNV4HR5daSTpvZtmD8Y

