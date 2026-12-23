-- 0002_seed: realistic EUR seed data. Explicit ids via OVERRIDING SYSTEM VALUE so
-- foreign keys line up; listings/images/keys are generated to guarantee stock.

INSERT INTO platform (id, name) OVERRIDING SYSTEM VALUE VALUES
    (1, 'Steam'), (2, 'Xbox'), (3, 'PlayStation');

INSERT INTO region (id, code, name) OVERRIDING SYSTEM VALUE VALUES
    (1, 'EU', 'Europe'), (2, 'US', 'United States'), (3, 'GLOBAL', 'Global');

INSERT INTO category (id, tag, name) OVERRIDING SYSTEM VALUE VALUES
    (1, 'rpg', 'RPG'), (2, 'shooter', 'Shooter'), (3, 'strategy', 'Strategy'), (4, 'giftcard', 'Gift Card');

INSERT INTO seller (id, name, handle, rating, rating_count, is_active) OVERRIDING SYSTEM VALUE VALUES
    (1, 'KeyVault', 'keyvault', 4.8, 1203, true),
    (2, 'GameHub', 'gamehub', 4.6, 820, true),
    (3, 'PixelKeys', 'pixelkeys', 4.9, 2540, true),
    (4, 'NorthStar', 'northstar', 4.4, 311, true);

INSERT INTO product (id, tag, title, description, platform_id, category_id, attributes, created_at) OVERRIDING SYSTEM VALUE VALUES
    (1,  'cyber-quest',        'Cyber Quest',           'A neon open-world RPG set in a frozen megacity.', 1, 1, '{"genre":"RPG","releaseYear":2026}', now() - interval '1 day'),
    (2,  'arctic-ops',         'Arctic Ops',            'Tactical winter shooter with co-op raids.',       3, 2, '{"genre":"Shooter"}',               now() - interval '2 day'),
    (3,  'pixel-saga',         'Pixel Saga',            'Retro pixel-art RPG adventure.',                  1, 1, '{"genre":"RPG"}',                   now() - interval '3 day'),
    (4,  'holiday-heist',      'Holiday Heist',         'Festive stealth strategy caper.',                 2, 3, '{"genre":"Strategy"}',              now() - interval '4 day'),
    (5,  'festive-farm',       'Festive Farm',          'Cozy winter farming simulator.',                  1, 3, '{"genre":"Simulation"}',            now() - interval '5 day'),
    (6,  'frost-legends',      'Frost Legends',         'Epic fantasy RPG in a world of eternal snow.',    3, 1, '{"genre":"RPG"}',                   now() - interval '6 day'),
    (7,  'dragon-winter',      'Dragon Winter',         'Dragon-riding action RPG.',                       1, 1, '{"genre":"RPG"}',                   now() - interval '7 day'),
    (8,  'galaxy-front',       'Galaxy Front',          'Sci-fi squad-based shooter.',                     2, 2, '{"genre":"Shooter"}',               now() - interval '8 day'),
    (9,  'snow-racer',         'Snow Racer',            'Arcade winter racing championship.',              2, 3, '{"genre":"Racing"}',                now() - interval '9 day'),
    (10, 'eneba-giftcard-20',  'Eneba Gift Card 20 EUR','Digital gift card worth 20 EUR.',                 1, 4, '{"value":20}',                      now() - interval '10 day');

-- 3 images per product; position 0 is the cover.
INSERT INTO product_image (product_id, url, position)
SELECT p.id, 'https://picsum.photos/seed/' || p.tag || '-' || g || '/600/800', g
FROM product p, generate_series(0, 2) AS g;

-- Each product gets 2 seller listings (even id-sum), with varied EUR prices and regions.
INSERT INTO listing (product_id, seller_id, region_id, price, currency)
SELECT p.id, s.id,
       ((p.id + s.id) % 3) + 1,
       round((5 + ((p.id * 3 + s.id * 7) % 45))::numeric + 0.99, 2),
       'EUR'
FROM product p, seller s
WHERE ((p.id + s.id) % 2) = 0;

-- 25 available keys per listing (stock for the cart/stock-limit rule).
INSERT INTO activation_key (listing_id, code, status)
SELECT l.id, 'KEY-' || l.id || '-' || g, 'available'
FROM listing l, generate_series(1, 25) AS g;
