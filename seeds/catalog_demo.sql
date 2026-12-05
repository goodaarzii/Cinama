BEGIN;

INSERT INTO genres (id, name, slug)
VALUES
    ('aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', 'Science Fiction', 'science-fiction'),
    ('bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb', 'Drama', 'drama')
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name;

INSERT INTO people (id, name, biography, profile_image_url)
VALUES
    ('cccccccc-cccc-4ccc-8ccc-cccccccccccc', 'Sample Actor', 'A demo cast member for local API testing.', NULL),
    ('dddddddd-dddd-4ddd-8ddd-dddddddddddd', 'Sample Director', 'A demo director for local API testing.', NULL)
ON CONFLICT (id) DO UPDATE
SET name = EXCLUDED.name,
    biography = EXCLUDED.biography,
    profile_image_url = EXCLUDED.profile_image_url,
    updated_at = NOW();

INSERT INTO titles (
    id,
    type,
    title,
    description,
    release_date,
    runtime_minutes,
    maturity_rating
)
VALUES
    (
        '11111111-1111-4111-8111-111111111111',
        'movie',
        'Sample Movie',
        'A sample movie for testing Catalog search and filters.',
        '2024-01-15',
        110,
        'PG-13'
    ),
    (
        '22222222-2222-4222-8222-222222222222',
        'series',
        'Sample Series',
        'A sample series for testing seasons and episodes.',
        '2023-06-01',
        NULL,
        'TV-14'
    ),
    (
        '66666666-6666-4666-8666-666666666666',
        'movie',
        'Big Buck Bunny',
        'The Blender Foundation open movie, included as an openly licensed image demo.',
        '2008-05-30',
        10,
        'G'
    )
ON CONFLICT (id) DO UPDATE
SET type = EXCLUDED.type,
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    release_date = EXCLUDED.release_date,
    runtime_minutes = EXCLUDED.runtime_minutes,
    maturity_rating = EXCLUDED.maturity_rating,
    updated_at = NOW();

INSERT INTO catalog_images (
    id, title_id, image_type, url, alt_text, attribution, source_url, license, sort_order, is_primary
)
VALUES (
    '77777777-7777-4777-8777-777777777777',
    '66666666-6666-4666-8666-666666666666',
    'poster',
    'https://upload.wikimedia.org/wikipedia/commons/c/c5/Big_buck_bunny_poster_big.jpg',
    'Big Buck Bunny poster',
    '(c) copyright Blender Foundation | www.bigbuckbunny.org',
    'https://commons.wikimedia.org/wiki/File:Big_buck_bunny_poster_big.jpg',
    'CC BY 3.0',
    0,
    TRUE
)
ON CONFLICT (id) DO UPDATE
SET title_id = EXCLUDED.title_id,
    image_type = EXCLUDED.image_type,
    url = EXCLUDED.url,
    alt_text = EXCLUDED.alt_text,
    attribution = EXCLUDED.attribution,
    source_url = EXCLUDED.source_url,
    license = EXCLUDED.license,
    sort_order = EXCLUDED.sort_order,
    is_primary = EXCLUDED.is_primary,
    updated_at = NOW();

INSERT INTO title_genres (title_id, genre_id)
SELECT demo.title_id, genres.id
FROM (
    VALUES
        ('11111111-1111-4111-8111-111111111111'::uuid, 'science-fiction'),
        ('11111111-1111-4111-8111-111111111111'::uuid, 'drama'),
        ('22222222-2222-4222-8222-222222222222'::uuid, 'science-fiction')
) AS demo(title_id, genre_slug)
JOIN genres ON genres.slug = demo.genre_slug
ON CONFLICT DO NOTHING;

INSERT INTO title_cast (title_id, person_id, role, character_name, billing_order)
VALUES
    (
        '11111111-1111-4111-8111-111111111111',
        'cccccccc-cccc-4ccc-8ccc-cccccccccccc',
        'cast',
        'Alex Example',
        1
    ),
    (
        '11111111-1111-4111-8111-111111111111',
        'dddddddd-dddd-4ddd-8ddd-dddddddddddd',
        'director',
        NULL,
        2
    )
ON CONFLICT (title_id, person_id, role) DO UPDATE
SET character_name = EXCLUDED.character_name,
    billing_order = EXCLUDED.billing_order;

INSERT INTO seasons (id, title_id, season_number, name, release_date)
VALUES (
    '33333333-3333-4333-8333-333333333333',
    '22222222-2222-4222-8222-222222222222',
    1,
    'Season 1',
    '2023-06-01'
)
ON CONFLICT (id) DO UPDATE
SET title_id = EXCLUDED.title_id,
    season_number = EXCLUDED.season_number,
    name = EXCLUDED.name,
    release_date = EXCLUDED.release_date,
    updated_at = NOW();

INSERT INTO episodes (
    id,
    season_id,
    episode_number,
    title,
    description,
    release_date,
    runtime_minutes
)
VALUES
    (
        '44444444-4444-4444-8444-444444444444',
        '33333333-3333-4333-8333-333333333333',
        1,
        'Pilot',
        'The first sample episode.',
        '2023-06-01',
        48
    ),
    (
        '55555555-5555-4555-8555-555555555555',
        '33333333-3333-4333-8333-333333333333',
        2,
        'Second Contact',
        'The second sample episode.',
        '2023-06-08',
        51
    )
ON CONFLICT (id) DO UPDATE
SET season_id = EXCLUDED.season_id,
    episode_number = EXCLUDED.episode_number,
    title = EXCLUDED.title,
    description = EXCLUDED.description,
    release_date = EXCLUDED.release_date,
    runtime_minutes = EXCLUDED.runtime_minutes,
    updated_at = NOW();

COMMIT;