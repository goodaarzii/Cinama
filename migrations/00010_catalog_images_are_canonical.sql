-- +goose Up

INSERT INTO catalog_images (title_id, image_type, url, is_primary)
SELECT t.id, legacy.image_type, legacy.url, TRUE
FROM titles AS t
CROSS JOIN LATERAL (
    VALUES ('poster'::varchar, t.poster_url), ('backdrop'::varchar, t.backdrop_url)
) AS legacy(image_type, url)
WHERE legacy.url IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM catalog_images AS ci
      WHERE ci.title_id = t.id AND ci.image_type = legacy.image_type AND ci.is_primary
  );

INSERT INTO catalog_images (person_id, image_type, url, is_primary)
SELECT p.id, 'profile', p.profile_image_url, TRUE
FROM people AS p
WHERE p.profile_image_url IS NOT NULL
  AND NOT EXISTS (
      SELECT 1 FROM catalog_images AS ci
      WHERE ci.person_id = p.id AND ci.image_type = 'profile' AND ci.is_primary
  );

ALTER TABLE titles DROP COLUMN poster_url, DROP COLUMN backdrop_url;
ALTER TABLE people DROP COLUMN profile_image_url;

-- +goose Down

ALTER TABLE titles ADD COLUMN poster_url TEXT;
ALTER TABLE titles ADD COLUMN backdrop_url TEXT;
ALTER TABLE people ADD COLUMN profile_image_url TEXT;

UPDATE titles AS t
SET poster_url = ci.url
FROM catalog_images AS ci
WHERE ci.title_id = t.id AND ci.image_type = 'poster' AND ci.is_primary;

UPDATE titles AS t
SET backdrop_url = ci.url
FROM catalog_images AS ci
WHERE ci.title_id = t.id AND ci.image_type = 'backdrop' AND ci.is_primary;

UPDATE people AS p
SET profile_image_url = ci.url
FROM catalog_images AS ci
WHERE ci.person_id = p.id AND ci.image_type = 'profile' AND ci.is_primary;