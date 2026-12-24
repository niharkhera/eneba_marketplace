-- 0002_seed: ~256 products for pagination testing, EUR, with deliberate edge cases.
-- Lookups + 10 hand-named demo products first (so fuzzy search stays demoable),
-- then procedurally generated products, listings, images and keys.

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

-- 10 hand-named demo products (ids 1..10).
INSERT INTO product (id, tag, title, description, platform_id, category_id, attributes, created_at) OVERRIDING SYSTEM VALUE VALUES
    (1,  'cyber-quest',       'Cyber Quest',            'A neon open-world RPG set in a frozen megacity.', 1, 1, '{"genre":"RPG","releaseYear":2026}', now() - interval '1 hour'),
    (2,  'arctic-ops',        'Arctic Ops',             'Tactical winter shooter with co-op raids.',       3, 2, '{"genre":"Shooter"}',               now() - interval '2 hour'),
    (3,  'pixel-saga',        'Pixel Saga',             'Retro pixel-art RPG adventure.',                  1, 1, '{"genre":"RPG"}',                   now() - interval '3 hour'),
    (4,  'holiday-heist',     'Holiday Heist',          'Festive stealth strategy caper.',                 2, 3, '{"genre":"Strategy"}',              now() - interval '4 hour'),
    (5,  'festive-farm',      'Festive Farm',           'Cozy winter farming simulator.',                  1, 3, '{"genre":"Simulation"}',            now() - interval '5 hour'),
    (6,  'frost-legends',     'Frost Legends',          'Epic fantasy RPG in a world of eternal snow.',    3, 1, '{"genre":"RPG"}',                   now() - interval '6 hour'),
    (7,  'dragon-winter',     'Dragon Winter',          'Dragon-riding action RPG.',                       1, 1, '{"genre":"RPG"}',                   now() - interval '7 hour'),
    (8,  'galaxy-front',      'Galaxy Front',           'Sci-fi squad-based shooter.',                     2, 2, '{"genre":"Shooter"}',               now() - interval '8 hour'),
    (9,  'snow-racer',        'Snow Racer',             'Arcade winter racing championship.',              2, 3, '{"genre":"Racing"}',                now() - interval '9 hour'),
    (10, 'eneba-giftcard-20', 'Eneba Gift Card 20 EUR', 'Digital gift card worth 20 EUR.',                 1, 4, '{"value":20}',                      now() - interval '10 hour');

-- Procedurally generated products (ids 11..256). Titles come from adjective+noun word
-- lists so search still works. Edge cases are woven in via CASE/modulo:
--   * ~1 in 17 has NO category (category_id NULL)  -> "no genre" edge
--   * id 11 gets an intentionally very long title    -> layout edge
INSERT INTO product (id, tag, title, description, platform_id, category_id, attributes, created_at)
OVERRIDING SYSTEM VALUE
SELECT
    g,
    'game-' || g,
    CASE WHEN g = 11
        THEN 'The Extraordinarily Long Winter Chronicles of the Frostbound Realm: Definitive Collector''s Holiday Edition'
        ELSE (ARRAY['Frost','Cyber','Pixel','Dragon','Shadow','Galaxy','Snow','Arctic','Festive','Holiday','Neon','Iron','Crystal','Storm','Ember','Lunar'])[1 + ((g / 16) % 16)]
             || ' ' ||
             (ARRAY['Quest','Ops','Saga','Legends','Racer','Front','Heist','Farm','Winter','Realm','Siege','Rising','Tactics','Odyssey','Arena','Chronicles'])[1 + (g % 16)]
    END,
    'Seeded demo product #' || g || '.',
    1 + (g % 3),                                        -- platform 1..3
    CASE WHEN g % 17 = 0 THEN NULL ELSE 1 + (g % 4) END, -- some have no category
    '{}',
    now() - (g || ' hours')::interval
FROM generate_series(11, 256) AS g;

-- 3 images per product; position 0 = cover.
INSERT INTO product_image (product_id, url, position)
SELECT p.id, 'https://picsum.photos/seed/' || p.tag || '-' || g || '/600/800', g
FROM product p, generate_series(0, 2) AS g;

-- ~2 seller listings per product (even id-sum), varied EUR prices incl. extremes.
INSERT INTO listing (product_id, seller_id, region_id, price, currency)
SELECT p.id, s.id,
       1 + ((p.id + s.id) % 3),
       round((0.5 + ((p.id * 7 + s.id * 13) % 200))::numeric + 0.49, 2),
       'EUR'
FROM product p, seller s
WHERE ((p.id + s.id) % 2) = 0;

-- Available keys for most listings (varied stock 5..24).
INSERT INTO activation_key (listing_id, code, status)
SELECT l.id, 'KEY-' || l.id || '-' || g, 'available'
FROM listing l
JOIN product p ON p.id = l.product_id, generate_series(1, 5 + (l.id % 20)) AS g
WHERE p.id % 23 <> 0;

-- Edge case: products where id % 23 = 0 are fully SOLD OUT (only 'sold' keys, 0 available).
INSERT INTO activation_key (listing_id, code, status)
SELECT l.id, 'SOLD-' || l.id || '-' || g, 'sold'
FROM listing l
JOIN product p ON p.id = l.product_id, generate_series(1, 3) AS g
WHERE p.id % 23 = 0;
