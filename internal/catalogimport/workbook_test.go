package catalogimport

import (
	"bytes"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"
)

func TestParseWorkbook(t *testing.T) {
	workbook, err := ParseWorkbook(bytes.NewReader(testWorkbookBytes(t, "10000000-0000-4000-8000-000000000001", true)))
	if err != nil {
		t.Fatalf("ParseWorkbook() error = %v", err)
	}
	if len(workbook.Genres) != 1 || len(workbook.People) != 2 || len(workbook.Titles) != 2 {
		t.Fatalf("unexpected entity counts: genres=%d people=%d titles=%d", len(workbook.Genres), len(workbook.People), len(workbook.Titles))
	}
	if workbook.People[1].Key != "20000000-0000-4000-8000-000000000002" || workbook.People[1].Name != "Referenced Person" || len(workbook.Credits) != 2 {
		t.Fatalf("reference-only person was not parsed for its credit: people=%+v credits=%+v", workbook.People, workbook.Credits)
	}
	if workbook.Titles[0].Key != "30000000-0000-4000-8000-000000000001" || workbook.Titles[0].RuntimeMinutes == nil || *workbook.Titles[0].RuntimeMinutes != 100 {
		t.Fatalf("movie fields were not parsed correctly: %+v", workbook.Titles[0])
	}
	if len(workbook.Seasons) != 1 || workbook.Seasons[0].SeriesKey != "30000000-0000-4000-8000-000000000002" {
		t.Fatalf("season fields were not parsed correctly: %+v", workbook.Seasons)
	}
	if len(workbook.Episodes) != 1 || workbook.Episodes[0].SeasonKey != workbook.Seasons[0].Key {
		t.Fatalf("episode fields were not parsed correctly: %+v", workbook.Episodes)
	}
	if len(workbook.Images) != 0 || workbook.ImagePlaceholders != 1 || len(workbook.Videos) != 0 || workbook.VideoPlaceholders != 1 {
		t.Fatalf("blank media rows were not counted as placeholders: images=%d/%d videos=%d/%d", len(workbook.Images), workbook.ImagePlaceholders, len(workbook.Videos), workbook.VideoPlaceholders)
	}
}

func TestParseWorkbookSupportsMissingExistingPeopleRefsSheet(t *testing.T) {
	workbook, err := ParseWorkbook(bytes.NewReader(testWorkbookBytes(t, "10000000-0000-4000-8000-000000000001", false)))
	if err != nil {
		t.Fatalf("ParseWorkbook() error = %v", err)
	}
	if len(workbook.People) != 1 {
		t.Fatalf("ParseWorkbook() people = %d, want 1 for legacy workbook", len(workbook.People))
	}
}

func TestParseWorkbookRejectsUnknownRelationshipKey(t *testing.T) {
	_, err := ParseWorkbook(bytes.NewReader(testWorkbookBytes(t, "10000000-0000-4000-8000-000000000099")))
	if err == nil || !strings.Contains(err.Error(), "missing genre key") {
		t.Fatalf("ParseWorkbook() error = %v, want missing genre reference error", err)
	}
}

func testWorkbookBytes(t *testing.T, titleGenreKey string, existingPeopleRefs ...bool) []byte {
	t.Helper()
	includeExistingPeopleRefs := len(existingPeopleRefs) > 0 && existingPeopleRefs[0]

	file := excelize.NewFile()
	if err := file.SetSheetName("Sheet1", "Genres"); err != nil {
		t.Fatalf("rename default worksheet: %v", err)
	}
	sheets := []struct {
		name string
		rows [][]string
	}{
		{
			name: "Genres",
			rows: [][]string{{"genre_key", "name", "slug"}, {"10000000-0000-4000-8000-000000000001", "Drama", "drama"}},
		},
		{
			name: "People",
			rows: [][]string{{"person_key", "name", "biography"}, {"20000000-0000-4000-8000-000000000001", "Test Actor", ""}},
		},
		{
			name: "Titles",
			rows: [][]string{
				{"title_key", "type", "title", "description", "release_date", "runtime_minutes", "maturity_rating"},
				{"30000000-0000-4000-8000-000000000001", "movie", "Test Movie", "A test.", "2020-01-02", "100", "PG"},
				{"30000000-0000-4000-8000-000000000002", "series", "Test Series", "A test series.", "2021-02-03", "", "TV-14"},
			},
		},
		{
			name: "TitleGenres",
			rows: [][]string{{"title_key", "genre_key"}, {"30000000-0000-4000-8000-000000000001", titleGenreKey}},
		},
		{
			name: "Credits",
			rows: [][]string{{"title_key", "person_key", "role", "character_name", "billing_order"}, {"30000000-0000-4000-8000-000000000001", "20000000-0000-4000-8000-000000000001", "actor", "Alex", "1"}},
		},
		{
			name: "Seasons",
			rows: [][]string{{"season_key", "series_key", "season_number", "name", "release_date"}, {"40000000-0000-4000-8000-000000000001", "30000000-0000-4000-8000-000000000002", "1", "Season 1", "2021-02-03"}},
		},
		{
			name: "Episodes",
			rows: [][]string{{"episode_key", "season_key", "episode_number", "title", "description", "release_date", "runtime_minutes"}, {"50000000-0000-4000-8000-000000000001", "40000000-0000-4000-8000-000000000001", "1", "Pilot", "First episode", "2021-02-03", "45"}},
		},
		{
			name: "Images",
			rows: [][]string{{"owner_type", "owner_key", "image_type", "url", "alt_text", "source_url", "attribution", "license", "sort_order", "is_primary"}, {"title", "30000000-0000-4000-8000-000000000001", "poster", "", "Test poster", "", "", "", "0", "TRUE"}},
		},
		{
			name: "Videos",
			rows: [][]string{{"owner_type", "owner_key", "video_url", "stream_format", "source_page", "license_permission_details"}, {"movie", "30000000-0000-4000-8000-000000000001", "", "HLS", "", ""}},
		},
	}
	if includeExistingPeopleRefs {
		sheets = append(sheets, struct {
			name string
			rows [][]string
		}{
			name: "ExistingPeopleRefs",
			rows: [][]string{{"person_key", "name", "source_workbook", "import_action"}, {"20000000-0000-4000-8000-000000000002", "Referenced Person", "Existing workbook / People", "reuse_existing_person_do_not_create"}},
		})
		sheets[4].rows = append(sheets[4].rows, []string{"30000000-0000-4000-8000-000000000001", "20000000-0000-4000-8000-000000000002", "director", "", "2"})
	}

	for index, sheet := range sheets {
		if index > 0 {
			if _, err := file.NewSheet(sheet.name); err != nil {
				t.Fatalf("create %s worksheet: %v", sheet.name, err)
			}
		}
		for rowIndex, values := range sheet.rows {
			for columnIndex, value := range values {
				cell, err := excelize.CoordinatesToCellName(columnIndex+1, rowIndex+1)
				if err != nil {
					t.Fatalf("make cell address: %v", err)
				}
				if err := file.SetCellValue(sheet.name, cell, value); err != nil {
					t.Fatalf("set %s!%s: %v", sheet.name, cell, err)
				}
			}
		}
	}

	buffer, err := file.WriteToBuffer()
	if err != nil {
		t.Fatalf("serialize workbook: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("close workbook: %v", err)
	}
	if buffer.Len() == 0 {
		t.Fatal("generated test workbook is empty")
	}
	return append([]byte(nil), buffer.Bytes()...)
}
