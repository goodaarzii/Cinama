package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	catalogimport "github.com/goodaarzii/Cinama/internal/catalogimport"
	postgresplatform "github.com/goodaarzii/Cinama/internal/platform/postgres"
)

func main() {
	workbookPath := flag.String("file", "", "path to the Cinama catalog import workbook (.xlsx)")
	apply := flag.Bool("apply", false, "commit changes; without this flag the import is rolled back as a dry run")
	flag.Parse()

	if strings.TrimSpace(*workbookPath) == "" {
		flag.Usage()
		os.Exit(2)
	}
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "unexpected positional arguments")
		flag.Usage()
		os.Exit(2)
	}

	if err := run(*workbookPath, *apply); err != nil {
		fmt.Fprintln(os.Stderr, "catalog import failed:", err)
		os.Exit(1)
	}
}

func run(workbookPath string, apply bool) error {
	file, err := os.Open(workbookPath)
	if err != nil {
		return fmt.Errorf("open workbook %q: %w", workbookPath, err)
	}
	defer file.Close()

	workbook, err := catalogimport.ParseWorkbook(file)
	if err != nil {
		return err
	}

	databaseURL, err := databaseURLFromEnvironment()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	pool, err := postgresplatform.NewPool(ctx, databaseURL)
	if err != nil {
		return fmt.Errorf("connect to PostgreSQL: %w", err)
	}
	defer pool.Close()

	result, err := catalogimport.Import(ctx, pool, workbook, apply)
	if err != nil {
		return err
	}
	printResult(result, apply)
	return nil
}

func databaseURLFromEnvironment() (string, error) {
	dbUser := strings.TrimSpace(os.Getenv("DB_USER"))
	if dbUser == "" {
		return "", errors.New("DB_USER is required; run through Task so the project .env is loaded")
	}

	databaseURL := &url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(envOr("DB_HOST", "127.0.0.1"), envOr("DB_PORT", "5433")),
		Path:   envOr("DB_NAME", "cinama"),
	}
	databaseURL.User = url.UserPassword(dbUser, os.Getenv("DB_PASSWORD"))
	query := url.Values{}
	query.Set("sslmode", envOr("DB_SSLMODE", "disable"))
	databaseURL.RawQuery = query.Encode()
	return databaseURL.String(), nil
}

func envOr(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func printResult(result catalogimport.Result, applied bool) {
	if applied {
		fmt.Println("Catalog workbook import committed.")
	} else {
		fmt.Println("Dry run completed; all database changes were rolled back.")
	}
	fmt.Printf("Genres: %d (%d mapped to existing database IDs)\n", result.Genres, result.GenresMappedToExistingID)
	fmt.Printf("People: %d; titles: %d; title-genre links: %d; credits: %d\n", result.People, result.Titles, result.TitleGenres, result.Credits)
	fmt.Printf("Seasons: %d; episodes: %d; images imported: %d (blank URLs skipped: %d); video links imported: %d (blank URLs skipped: %d)\n",
		result.Seasons, result.Episodes, result.Images, result.ImagePlaceholdersSkipped, result.Videos, result.VideoPlaceholdersSkipped)
	for _, mapping := range result.GenreMappings {
		fmt.Printf("Reused existing genre %q: workbook key %s -> database ID %s\n", mapping.Name, mapping.Key, mapping.ID)
	}
	if !applied {
		fmt.Println("Add --apply to commit this import.")
	}
}
