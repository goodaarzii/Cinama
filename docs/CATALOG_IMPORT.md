# Catalog Workbook Import

The command `cmd/catalog-import` imports the workbook's catalog sheets directly into the PostgreSQL database configured by the project's `.env`. Run it through `task` so the dotenv settings are loaded. The importer validates keys, dates, types, and relationships before writing; database work is transactional.

## Run it

From GoLand's Terminal at the project root, first preview the import. Without `--apply`, the importer executes the full transaction and rolls it back, so this is a real database validation without persisting rows:

Make sure pending migrations are applied first with `task migrate:up`.

```powershell
task catalog:import -- --file "C:\Users\ASUS\Downloads\Cinama_Catalog_Import_Workbook.xlsx"
```

Review the counts and UUID mappings printed by the dry run. If they look right, commit it:

```powershell
task catalog:import -- --file "C:\Users\ASUS\Downloads\Cinama_Catalog_Import_Workbook.xlsx" --apply
```

The import order is genres, people, titles, title/genre links, credits, seasons, episodes, images, then video URLs. It preserves workbook UUIDs for inserted people, titles, seasons, and episodes. If present, `ExistingPeopleRefs` rows are imported as people too, so credit relationships still work when the earlier catalog data is absent. Genres are matched by their unique slug: if a slug already exists, that database genre is reused and its ID is reported, so dependent links point to the existing genre rather than creating a duplicate.

The importer is repeatable and non-destructive to unrelated catalog rows: it does not truncate tables or delete existing data. It updates rows with matching workbook IDs and adds missing relationships. Empty image and video URLs are skipped; populated image URLs and their metadata are imported, and video URLs are saved on movies or episodes. The workbook's video `source_page` and `license_permission_details` fields are not stored by the current Catalog schema. `AdminSetup` and `Sources` are reference-only sheets and are not imported.

After import, verify the public API, for example:

```text
GET http://localhost:8080/api/v1/catalog/titles
GET http://localhost:8080/api/v1/catalog/titles/654c6829-9c95-4e20-bfc4-c52675dc3438
GET http://localhost:8080/api/v1/catalog/titles/a87de202-0b86-4b6d-bcb3-499ae259efca/seasons
```

The content metadata may be added to the database, but the listed movies and series are not thereby licensed for streaming or image reuse. Use only media and artwork you are authorized to display or stream.