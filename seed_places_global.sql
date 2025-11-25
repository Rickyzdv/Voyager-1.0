-- Opcional: si quieres limpiar primero (OJITO: esto NO borra trips/experiences, solo los deja con place_id huérfano si apuntan a lugares viejos)
-- TRUNCATE TABLE places RESTART IDENTITY CASCADE;

-- =========================
-- 🌏 ASIA / JAPÓN / ASIA
-- =========================

INSERT INTO places (name, country, city, description, latitude, longitude, created_at, updated_at, image_path) VALUES
('Tokyo - Shinjuku', 'Japan', 'Tokyo', 'Skyscrapers, nightlife and major transport hub in Tokyo.', 35.6938, 139.7034, NOW(), NOW(), ''),
('Tokyo - Shibuya Crossing', 'Japan', 'Tokyo', 'Famous scramble crossing and youth district.', 35.6595, 139.7005, NOW(), NOW(), ''),
('Tokyo - Akihabara', 'Japan', 'Tokyo', 'Electronics, anime and gaming district.', 35.7023, 139.7745, NOW(), NOW(), ''),
('Tokyo - Asakusa & Senso-ji', 'Japan', 'Tokyo', 'Historic temple area with traditional streets.', 35.7148, 139.7967, NOW(), NOW(), ''),
('Tokyo - Odaiba', 'Japan', 'Tokyo', 'Futuristic bay area with malls and attractions.', 35.6224, 139.7760, NOW(), NOW(), ''),
('Tokyo - Ueno Park', 'Japan', 'Tokyo', 'Large park with museums and cherry blossoms.', 35.7156, 139.7745, NOW(), NOW(), ''),
('Kyoto - Gion District', 'Japan', 'Kyoto', 'Traditional geisha district with wooden machiya houses.', 35.0037, 135.7788, NOW(), NOW(), ''),
('Kyoto - Fushimi Inari Taisha', 'Japan', 'Kyoto', 'Shrine famous for thousands of red torii gates.', 34.9671, 135.7727, NOW(), NOW(), ''),
('Kyoto - Arashiyama Bamboo Grove', 'Japan', 'Kyoto', 'Scenic bamboo forest and river area.', 35.0094, 135.6668, NOW(), NOW(), ''),
('Osaka - Namba & Dotonbori', 'Japan', 'Osaka', 'Neon lights, food and canal views.', 34.6687, 135.5010, NOW(), NOW(), ''),
('Osaka - Umeda', 'Japan', 'Osaka', 'Business and shopping district with city views.', 34.7025, 135.4959, NOW(), NOW(), ''),
('Nara Park', 'Japan', 'Nara', 'Temple complex and free-roaming deer.', 34.6851, 135.8050, NOW(), NOW(), ''),
('Hiroshima Peace Memorial Park', 'Japan', 'Hiroshima', 'Memorial park dedicated to peace.', 34.3955, 132.4536, NOW(), NOW(), ''),
('Sapporo City Center', 'Japan', 'Sapporo', 'Capital of Hokkaido, famous for snow and beer.', 43.0618, 141.3545, NOW(), NOW(), ''),
('Mount Fuji - Kawaguchiko', 'Japan', 'Fujikawaguchiko', 'Lake area with views of Mt. Fuji.', 35.3606, 138.7274, NOW(), NOW(), ''),

('Seoul - Myeongdong', 'South Korea', 'Seoul', 'Shopping district in central Seoul.', 37.5637, 126.9827, NOW(), NOW(), ''),
('Seoul - Hongdae', 'South Korea', 'Seoul', 'Youth area with cafes, nightlife and street art.', 37.5572, 126.9245, NOW(), NOW(), ''),
('Busan - Haeundae Beach', 'South Korea', 'Busan', 'Popular beach and skyscraper-lined bay.', 35.1587, 129.1604, NOW(), NOW(), ''),

('Beijing - Forbidden City', 'China', 'Beijing', 'Historic imperial palace complex.', 39.9163, 116.3972, NOW(), NOW(), ''),
('Beijing - Tiananmen Square', 'China', 'Beijing', 'Large central square in Beijing.', 39.9055, 116.3976, NOW(), NOW(), ''),
('Shanghai - The Bund', 'China', 'Shanghai', 'Riverfront with colonial buildings and skyline views.', 31.2400, 121.4900, NOW(), NOW(), ''),
('Shanghai - Pudong Skyline', 'China', 'Shanghai', 'Modern skyscraper district with iconic towers.', 31.2336, 121.5055, NOW(), NOW(), ''),

('Hong Kong - Victoria Peak', 'China (Hong Kong SAR)', 'Hong Kong', 'Viewpoint over Hong Kong skyline.', 22.2758, 114.1455, NOW(), NOW(), ''),

('Bangkok - Old Town & Grand Palace', 'Thailand', 'Bangkok', 'Historic temples and palace complex.', 13.7500, 100.4910, NOW(), NOW(), ''),
('Bangkok - Sukhumvit', 'Thailand', 'Bangkok', 'Modern district with malls and nightlife.', 13.7370, 100.5610, NOW(), NOW(), ''),
('Chiang Mai - Old City', 'Thailand', 'Chiang Mai', 'Walled old town with many temples.', 18.7883, 98.9853, NOW(), NOW(), ''),

('Singapore - Marina Bay', 'Singapore', 'Singapore', 'Iconic bay with skyline, Merlion and Marina Bay Sands.', 1.2834, 103.8607, NOW(), NOW(), ''),
('Singapore - Orchard Road', 'Singapore', 'Singapore', 'Main shopping avenue.', 1.3050, 103.8318, NOW(), NOW(), ''),

('Bali - Ubud', 'Indonesia', 'Ubud', 'Cultural heart of Bali with rice terraces.', -8.5060, 115.2625, NOW(), NOW(), ''),
('Bali - Seminyak', 'Indonesia', 'Seminyak', 'Beach resort area with restaurants and nightlife.', -8.6900, 115.1686, NOW(), NOW(), ''),

('Agra - Taj Mahal', 'India', 'Agra', 'World-famous marble mausoleum.', 27.1751, 78.0421, NOW(), NOW(), ''),
('Jaipur - Old City', 'India', 'Jaipur', 'The Pink City with forts and palaces.', 26.9124, 75.7873, NOW(), NOW(), ''),
('New Delhi - India Gate Area', 'India', 'New Delhi', 'Monument and ceremonial boulevard.', 28.6129, 77.2295, NOW(), NOW(), '');

-- =========================
-- 🌍 EUROPA
-- =========================

INSERT INTO places (name, country, city, description, latitude, longitude, created_at, updated_at, image_path) VALUES
('Paris - Eiffel Tower', 'France', 'Paris', 'Iconic iron tower on the Champ de Mars.', 48.8584, 2.2945, NOW(), NOW(), ''),
('Paris - Louvre Museum', 'France', 'Paris', 'Famous art museum with glass pyramid.', 48.8606, 2.3376, NOW(), NOW(), ''),
('Paris - Montmartre & Sacré-Cœur', 'France', 'Paris', 'Hilltop neighborhood with basilica and views.', 48.8867, 2.3431, NOW(), NOW(), ''),

('London - Westminster', 'United Kingdom', 'London', 'Big Ben, Houses of Parliament and Westminster Abbey.', 51.5007, -0.1246, NOW(), NOW(), ''),
('London - Tower Bridge & Tower of London', 'United Kingdom', 'London', 'Historic fortress and iconic bridge.', 51.5055, -0.0754, NOW(), NOW(), ''),
('London - Camden Town', 'United Kingdom', 'London', 'Alternative market area and canal.', 51.5390, -0.1426, NOW(), NOW(), ''),

('Edinburgh - Old Town', 'United Kingdom', 'Edinburgh', 'Medieval heart of the Scottish capital.', 55.9496, -3.1900, NOW(), NOW(), ''),

('Rome - Colosseum', 'Italy', 'Rome', 'Ancient amphitheater and symbol of Rome.', 41.8902, 12.4922, NOW(), NOW(), ''),
('Rome - Vatican City', 'Italy', 'Rome', 'Seat of the Catholic Church and St. Peter’s Basilica.', 41.9029, 12.4534, NOW(), NOW(), ''),
('Florence - Duomo Area', 'Italy', 'Florence', 'Renaissance city center around Santa Maria del Fiore.', 43.7731, 11.2556, NOW(), NOW(), ''),
('Venice - St. Mark''s Square', 'Italy', 'Venice', 'Central piazza with basilica and Campanile.', 45.4340, 12.3380, NOW(), NOW(), ''),

('Barcelona - Sagrada Família', 'Spain', 'Barcelona', 'Gaudí’s famous unfinished basilica.', 41.4036, 2.1744, NOW(), NOW(), ''),
('Barcelona - Gothic Quarter', 'Spain', 'Barcelona', 'Medieval streets near La Rambla.', 41.3839, 2.1763, NOW(), NOW(), ''),
('Madrid - Puerta del Sol', 'Spain', 'Madrid', 'Central square and hub of the city.', 40.4168, -3.7038, NOW(), NOW(), ''),
('Seville - Cathedral & Giralda', 'Spain', 'Seville', 'Gothic cathedral and bell tower.', 37.3861, -5.9928, NOW(), NOW(), ''),

('Lisbon - Alfama', 'Portugal', 'Lisbon', 'Historic hilltop neighborhood with viewpoints.', 38.7139, -9.1300, NOW(), NOW(), ''),
('Porto - Ribeira', 'Portugal', 'Porto', 'Colorful riverfront district.', 41.1409, -8.6110, NOW(), NOW(), ''),

('Amsterdam - Canal Belt', 'Netherlands', 'Amsterdam', 'UNESCO-listed canals with historic houses.', 52.3667, 4.8945, NOW(), NOW(), ''),
('Bruges - Historic Centre', 'Belgium', 'Bruges', 'Medieval town with canals and cobbled streets.', 51.2093, 3.2247, NOW(), NOW(), ''),

('Berlin - Brandenburg Gate', 'Germany', 'Berlin', 'Neoclassical gate and symbol of reunification.', 52.5163, 13.3777, NOW(), NOW(), ''),
('Munich - Marienplatz', 'Germany', 'Munich', 'Central square with the New Town Hall.', 48.1374, 11.5755, NOW(), NOW(), ''),

('Prague - Old Town Square', 'Czech Republic', 'Prague', 'Historic square with astronomical clock.', 50.0870, 14.4208, NOW(), NOW(), ''),
('Vienna - Ringstrasse', 'Austria', 'Vienna', 'Boulevard surrounding the historic inner city.', 48.2082, 16.3738, NOW(), NOW(), ''),
('Budapest - Buda Castle', 'Hungary', 'Budapest', 'Hilltop castle with views over the Danube.', 47.4969, 19.0399, NOW(), NOW(), ''),

('Athens - Acropolis', 'Greece', 'Athens', 'Ancient citadel with the Parthenon.', 37.9715, 23.7257, NOW(), NOW(), ''),
('Santorini - Oia', 'Greece', 'Oia', 'Whitewashed village with caldera views.', 36.4618, 25.3753, NOW(), NOW(), ''),

('Reykjavik - City Center', 'Iceland', 'Reykjavik', 'Small colorful capital close to nature.', 64.1466, -21.9426, NOW(), NOW(), '');

-- =========================
-- 🌎 AMÉRICAS
-- =========================

INSERT INTO places (name, country, city, description, latitude, longitude, created_at, updated_at, image_path) VALUES
('New York - Times Square', 'United States', 'New York', 'Brightest crossroads of Manhattan.', 40.7580, -73.9855, NOW(), NOW(), ''),
('New York - Central Park', 'United States', 'New York', 'Large urban park in the heart of Manhattan.', 40.7812, -73.9665, NOW(), NOW(), ''),
('New York - Brooklyn Bridge', 'United States', 'New York', 'Historic bridge connecting Manhattan and Brooklyn.', 40.7061, -73.9969, NOW(), NOW(), ''),

('Los Angeles - Hollywood', 'United States', 'Los Angeles', 'Film industry district and Hollywood Walk of Fame.', 34.0980, -118.3295, NOW(), NOW(), ''),
('Los Angeles - Santa Monica Pier', 'United States', 'Santa Monica', 'Beachfront pier with attractions.', 34.0100, -118.4962, NOW(), NOW(), ''),

('San Francisco - Golden Gate Bridge', 'United States', 'San Francisco', 'Iconic red suspension bridge.', 37.8199, -122.4783, NOW(), NOW(), ''),
('San Francisco - Fisherman''s Wharf', 'United States', 'San Francisco', 'Tourist waterfront area.', 37.8080, -122.4177, NOW(), NOW(), ''),

('Las Vegas - The Strip', 'United States', 'Las Vegas', 'Main boulevard with casinos and resorts.', 36.1126, -115.1728, NOW(), NOW(), ''),

('Chicago - Downtown & Millennium Park', 'United States', 'Chicago', 'Central area with Cloud Gate sculpture.', 41.8826, -87.6226, NOW(), NOW(), ''),
('Miami - South Beach', 'United States', 'Miami Beach', 'Beachfront district with Art Deco buildings.', 25.7907, -80.1300, NOW(), NOW(), ''),
('Orlando - Theme Park Area', 'United States', 'Orlando', 'Area near major theme parks.', 28.3852, -81.5639, NOW(), NOW(), ''),

('Mexico City - Centro Histórico', 'Mexico', 'Mexico City', 'Zócalo, cathedral and colonial core.', 19.4326, -99.1332, NOW(), NOW(), ''),
('Mexico City - Coyoacán', 'Mexico', 'Mexico City', 'Bohemian neighborhood with Frida Kahlo Museum.', 19.3522, -99.1639, NOW(), NOW(), ''),
('Guadalajara - Centro', 'Mexico', 'Guadalajara', 'Historic center with cathedral and plazas.', 20.6736, -103.3440, NOW(), NOW(), ''),
('Monterrey - Macroplaza', 'Mexico', 'Monterrey', 'Large central square with monuments.', 25.6714, -100.3090, NOW(), NOW(), ''),
('Cancún - Hotel Zone', 'Mexico', 'Cancún', 'Beachfront resort strip.', 21.1214, -86.8212, NOW(), NOW(), ''),
('Tulum - Beach Zone', 'Mexico', 'Tulum', 'Caribbean beach area near ruins.', 20.2110, -87.4654, NOW(), NOW(), ''),
('Playa del Carmen - Quinta Avenida', 'Mexico', 'Playa del Carmen', 'Pedestrian shopping and dining street.', 20.6296, -87.0739, NOW(), NOW(), ''),
('Oaxaca de Juárez - Centro', 'Mexico', 'Oaxaca', 'Colonial center with markets and churches.', 17.0594, -96.7216, NOW(), NOW(), ''),
('San Miguel de Allende - Centro', 'Mexico', 'San Miguel de Allende', 'Colonial town with iconic pink church.', 20.9140, -100.7430, NOW(), NOW(), ''),

('Buenos Aires - Palermo', 'Argentina', 'Buenos Aires', 'Trendy neighborhood with parks and nightlife.', -34.5889, -58.4305, NOW(), NOW(), ''),
('Buenos Aires - San Telmo', 'Argentina', 'Buenos Aires', 'Historic barrio with tango and markets.', -34.6210, -58.3716, NOW(), NOW(), ''),

('Rio de Janeiro - Copacabana', 'Brazil', 'Rio de Janeiro', 'World-famous city beach.', -22.9711, -43.1822, NOW(), NOW(), ''),
('Rio de Janeiro - Christ the Redeemer', 'Brazil', 'Rio de Janeiro', 'Statue overlooking the city.', -22.9519, -43.2105, NOW(), NOW(), ''),
('São Paulo - Avenida Paulista', 'Brazil', 'São Paulo', 'Financial and cultural avenue.', -23.5614, -46.6559, NOW(), NOW(), ''),

('Santiago - Centro Histórico', 'Chile', 'Santiago', 'Historic center of Chile''s capital.', -33.4489, -70.6693, NOW(), NOW(), ''),
('Valparaíso - Hills & Port', 'Chile', 'Valparaíso', 'Colorful hillside port city.', -33.0458, -71.6197, NOW(), NOW(), ''),

('Lima - Miraflores', 'Peru', 'Lima', 'Clifftop district overlooking the ocean.', -12.1211, -77.0308, NOW(), NOW(), ''),
('Cusco - Plaza de Armas', 'Peru', 'Cusco', 'Historic main square of the Inca capital.', -13.5160, -71.9780, NOW(), NOW(), ''),
('Machu Picchu', 'Peru', 'Machu Picchu', 'Inca citadel in the Andes.', -13.1631, -72.5450, NOW(), NOW(), ''),

('Bogotá - Chapinero', 'Colombia', 'Bogotá', 'Mixed residential and commercial district.', 4.6486, -74.0590, NOW(), NOW(), ''),
('Cartagena - Walled City', 'Colombia', 'Cartagena', 'Historic fortified old town on the Caribbean.', 10.4236, -75.5336, NOW(), NOW(), '');

-- =========================
-- 🌍 ÁFRICA Y MEDIO ORIENTE
-- =========================

INSERT INTO places (name, country, city, description, latitude, longitude, created_at, updated_at, image_path) VALUES
('Cairo - Giza Pyramids', 'Egypt', 'Giza', 'Pyramids and Sphinx on the Giza plateau.', 29.9792, 31.1342, NOW(), NOW(), ''),
('Cairo - Downtown & Nile Corniche', 'Egypt', 'Cairo', 'Busy center along the Nile River.', 30.0444, 31.2357, NOW(), NOW(), ''),

('Marrakesh - Medina & Jemaa el-Fnaa', 'Morocco', 'Marrakesh', 'Historic medina with bustling square.', 31.6295, -7.9811, NOW(), NOW(), ''),
('Fes - Old Medina', 'Morocco', 'Fes', 'Labyrinthine medieval city.', 34.0659, -4.9783, NOW(), NOW(), ''),

('Cape Town - V&A Waterfront', 'South Africa', 'Cape Town', 'Harborside area with shops and Table Mountain views.', -33.9080, 18.4159, NOW(), NOW(), ''),
('Cape Town - Table Mountain', 'South Africa', 'Cape Town', 'Flat-topped mountain overlooking the city.', -33.9628, 18.4098, NOW(), NOW(), ''),
('Johannesburg - Sandton', 'South Africa', 'Johannesburg', 'Modern business district.', -26.1076, 28.0567, NOW(), NOW(), ''),

('Nairobi - City Center', 'Kenya', 'Nairobi', 'Capital city close to national park.', -1.2864, 36.8172, NOW(), NOW(), ''),
('Serengeti National Park (Central)', 'Tanzania', 'Serengeti', 'World-renowned safari destination.', -2.3333, 34.8333, NOW(), NOW(), ''),
('Zanzibar - Stone Town', 'Tanzania', 'Zanzibar City', 'Historic center with narrow streets.', -6.1620, 39.1910, NOW(), NOW(), ''),

('Dubai - Marina', 'United Arab Emirates', 'Dubai', 'Skyscraper-lined waterfront district.', 25.0800, 55.1400, NOW(), NOW(), ''),
('Dubai - Downtown & Burj Khalifa', 'United Arab Emirates', 'Dubai', 'Modern downtown with tallest building.', 25.1972, 55.2744, NOW(), NOW(), ''),
('Abu Dhabi - Corniche', 'United Arab Emirates', 'Abu Dhabi', 'Seafront promenade with skyline views.', 24.4667, 54.3667, NOW(), NOW(), ''),

('Petra - Visitor Center', 'Jordan', 'Wadi Musa', 'Gateway to the ancient Nabatean city.', 30.3285, 35.4444, NOW(), NOW(), ''),
('Jerusalem - Old City', 'Israel', 'Jerusalem', 'Walled city with key religious sites.', 31.7767, 35.2345, NOW(), NOW(), '');

-- =========================
-- 🌏 OCEANÍA Y PACÍFICO
-- =========================

INSERT INTO places (name, country, city, description, latitude, longitude, created_at, updated_at, image_path) VALUES
('Sydney - Opera House & Harbour', 'Australia', 'Sydney', 'Iconic harbor with Opera House and bridge.', -33.8568, 151.2153, NOW(), NOW(), ''),
('Sydney - Bondi Beach', 'Australia', 'Sydney', 'Famous surf beach in eastern suburbs.', -33.8915, 151.2767, NOW(), NOW(), ''),
('Melbourne - CBD & Federation Square', 'Australia', 'Melbourne', 'Central business district with laneways.', -37.8136, 144.9631, NOW(), NOW(), ''),
('Brisbane - South Bank', 'Australia', 'Brisbane', 'Riverfront parklands and cultural precinct.', -27.4748, 153.0170, NOW(), NOW(), ''),
('Perth - City Center', 'Australia', 'Perth', 'Compact city on the Swan River.', -31.9523, 115.8613, NOW(), NOW(), ''),

('Auckland - Waterfront & Viaduct', 'New Zealand', 'Auckland', 'Harborside area with restaurants and marinas.', -36.8445, 174.7633, NOW(), NOW(), ''),
('Queenstown - Lakefront', 'New Zealand', 'Queenstown', 'Adventure capital on Lake Wakatipu.', -45.0312, 168.6626, NOW(), NOW(), ''),

('Nadi - Main Town', 'Fiji', 'Nadi', 'Tourist gateway to Fijian islands.', -17.7765, 177.4350, NOW(), NOW(), ''),

('Honolulu - Waikiki Beach', 'United States', 'Honolulu', 'Famous beachside neighborhood on Oahu.', 21.2767, -157.8275, NOW(), NOW(), '');
