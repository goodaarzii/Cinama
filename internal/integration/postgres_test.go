package integration

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	catalogapplication "github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	catalogpostgres "github.com/goodaarzii/Cinama/internal/modules/catalog/infrastructure/postgres"
	cataloghttp "github.com/goodaarzii/Cinama/internal/modules/catalog/transport/http"
	identitypostgres "github.com/goodaarzii/Cinama/internal/modules/identity/infrastructure/postgres"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	playbackapplication "github.com/goodaarzii/Cinama/internal/modules/playback/application"
	playbackdomain "github.com/goodaarzii/Cinama/internal/modules/playback/domain"
	playbackpostgres "github.com/goodaarzii/Cinama/internal/modules/playback/infrastructure/postgres"
	profilespostgres "github.com/goodaarzii/Cinama/internal/modules/profiles/infrastructure/postgres"
	reviewsapplication "github.com/goodaarzii/Cinama/internal/modules/reviews/application"
	reviewsdomain "github.com/goodaarzii/Cinama/internal/modules/reviews/domain"
	reviewspostgres "github.com/goodaarzii/Cinama/internal/modules/reviews/infrastructure/postgres"
	subscriptionapplication "github.com/goodaarzii/Cinama/internal/modules/subscription/application"
	subscriptionpostgres "github.com/goodaarzii/Cinama/internal/modules/subscription/infrastructure/postgres"
	subscriptionhttp "github.com/goodaarzii/Cinama/internal/modules/subscription/transport/http"
	postgresplatform "github.com/goodaarzii/Cinama/internal/platform/postgres"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

type integrationTokenVerifier struct {
	userID string
}

func (v integrationTokenVerifier) Verify(token string) (string, error) {
	if token != "integration-test-token" {
		return "", errors.New("invalid integration test token")
	}
	return v.userID, nil
}

func TestAdminCatalogAndPlaybackAgainstPostgres(t *testing.T) {
	ctx, pool, queries := integrationDatabase(t)
	users := identitypostgres.NewUserRepository(queries)
	profiles := profilespostgres.NewProfileRepository(queries)
	subscriptions := subscriptionpostgres.NewSubscriptionRepository(pool, queries)
	catalog := catalogpostgres.NewCatalogRepository(pool, queries)
	playback := playbackpostgres.NewPlaybackRepository(queries)
	reviews := reviewspostgres.NewReviewRepository(queries)

	user, err := users.Create(ctx, fmt.Sprintf("ci-%d@example.test", time.Now().UnixNano()), "integration-test-hash")
	if err != nil {
		t.Fatalf("create integration user: %v", err)
	}
	titleID := ""
	personID := ""
	planID := ""
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if titleID != "" {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM titles WHERE id = $1::uuid`, titleID); err != nil {
				t.Errorf("delete integration title: %v", err)
			}
		}
		if personID != "" {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM people WHERE id = $1::uuid`, personID); err != nil {
				t.Errorf("delete integration person: %v", err)
			}
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE id = $1::uuid`, user.ID); err != nil {
			t.Errorf("delete integration user: %v", err)
		}
		if planID != "" {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM subscription_plans WHERE id = $1::uuid`, planID); err != nil {
				t.Errorf("delete integration plan: %v", err)
			}
		}
	})

	person, err := catalogapplication.NewCreatePersonUseCase(catalog).Execute(ctx, catalogapplication.CreatePersonInput{
		Name:      "Integration Cast Member",
		Biography: "A person created for the integration test.",
	})
	if err != nil {
		t.Fatalf("create integration person: %v", err)
	}
	personID = person.ID

	gin.SetMode(gin.TestMode)
	router := gin.New()
	adminCatalog := router.Group("/api/v1/admin/catalog")
	adminCatalog.Use(identityhttp.AuthMiddleware(integrationTokenVerifier{userID: user.ID}))
	adminCatalog.Use(identityhttp.AdminMiddleware(users))
	cataloghttp.RegisterAdminRoutes(adminCatalog, cataloghttp.NewAdminHandler(cataloghttp.AdminUseCases{
		CreateTitle: catalogapplication.NewCreateTitleUseCase(catalog),
	}))
	adminSubscriptions := router.Group("/api/v1/admin/subscriptions")
	adminSubscriptions.Use(identityhttp.AuthMiddleware(integrationTokenVerifier{userID: user.ID}))
	adminSubscriptions.Use(identityhttp.AdminMiddleware(users))
	subscriptionhttp.RegisterAdminRoutes(adminSubscriptions, subscriptionhttp.NewAdminHandler(
		subscriptionapplication.NewCreatePlanUseCase(subscriptions),
	))

	titleName := fmt.Sprintf("CI integration movie %d", time.Now().UnixNano())
	releaseDate := time.Now().UTC().Format("2006-01-02")
	streamURL := "https://media.example.test/integration/master.m3u8"
	requestBody := fmt.Sprintf(
		`{"type":"movie","title":%q,"description":"integration fixture","release_date":%q,"video_url":%q,"cast":[{"person_id":%q,"role":"actor","character_name":"Integration Character","billing_order":1}]}`,
		titleName,
		releaseDate,
		streamURL,
		personID,
	)
	createRequest := func() *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/catalog/titles", strings.NewReader(requestBody))
		request.Header.Set("Authorization", "Bearer integration-test-token")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}

	response := createRequest()
	if response.Code != http.StatusForbidden {
		t.Fatalf("regular user create status = %d, want %d; body: %s", response.Code, http.StatusForbidden, response.Body.String())
	}
	var createdTitles int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM titles WHERE title = $1`, titleName).Scan(&createdTitles); err != nil {
		t.Fatalf("count titles after denied admin write: %v", err)
	}
	if createdTitles != 0 {
		t.Fatalf("denied admin write created %d title(s)", createdTitles)
	}

	if _, err := pool.Exec(ctx, `UPDATE users SET role = 'admin', updated_at = NOW() WHERE id = $1::uuid`, user.ID); err != nil {
		t.Fatalf("promote integration user: %v", err)
	}
	response = createRequest()
	if response.Code != http.StatusCreated {
		t.Fatalf("admin create status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if err := pool.QueryRow(ctx, `SELECT id::text FROM titles WHERE title = $1`, titleName).Scan(&titleID); err != nil {
		t.Fatalf("load created title id: %v", err)
	}
	personWithCredits, err := catalogapplication.NewGetPersonUseCase(catalog).Execute(ctx, personID)
	if err != nil || len(personWithCredits.Credits) != 1 || personWithCredits.Credits[0].Title.ID != titleID {
		t.Fatalf("person detail credits = %+v, error = %v", personWithCredits.Credits, err)
	}

	profile, err := profiles.Create(ctx, user.ID, "Integration profile")
	if err != nil {
		t.Fatalf("create integration profile: %v", err)
	}
	createReview := reviewsapplication.NewCreateReviewUseCase(reviews)
	review, err := createReview.Execute(ctx, user.ID, profile.ID, titleID, 5, "A useful integration review.")
	if err != nil || review.Rating != 5 {
		t.Fatalf("create integration review = %+v, error = %v", review, err)
	}
	if _, err := createReview.Execute(ctx, user.ID, profile.ID, titleID, 4, "Duplicate."); !errors.Is(err, reviewsdomain.ErrReviewAlreadyExists) {
		t.Fatalf("duplicate review error = %v, want %v", err, reviewsdomain.ErrReviewAlreadyExists)
	}
	getOwnReview := reviewsapplication.NewGetOwnReviewUseCase(reviews)
	if _, err := getOwnReview.Execute(ctx, user.ID, "00000000-0000-4000-8000-000000000000", titleID); !errors.Is(err, reviewsdomain.ErrProfileNotFound) {
		t.Fatalf("review for unowned profile error = %v, want %v", err, reviewsdomain.ErrProfileNotFound)
	}
	secondProfile, err := profiles.Create(ctx, user.ID, "Second integration profile")
	if err != nil {
		t.Fatalf("create second integration profile: %v", err)
	}
	if _, err := createReview.Execute(ctx, user.ID, secondProfile.ID, titleID, 2, "Not for me."); err != nil {
		t.Fatalf("create second integration review: %v", err)
	}
	listReviews := reviewsapplication.NewListReviewsUseCase(reviews)
	reviewList, err := listReviews.Execute(ctx, titleID, 1, 10, reviewsdomain.ReviewSortNewest)
	if err != nil || reviewList.ReviewCount != 2 || reviewList.AverageRating != 3.5 {
		t.Fatalf("review list = %+v, error = %v", reviewList, err)
	}
	highestReviews, err := listReviews.Execute(ctx, titleID, 1, 10, reviewsdomain.ReviewSortHighest)
	if err != nil || len(highestReviews.Reviews) != 2 || highestReviews.Reviews[0].Rating != 5 {
		t.Fatalf("highest-rated reviews = %+v, error = %v", highestReviews, err)
	}
	lowestReviews, err := listReviews.Execute(ctx, titleID, 1, 10, reviewsdomain.ReviewSortLowest)
	if err != nil || len(lowestReviews.Reviews) != 2 || lowestReviews.Reviews[0].Rating != 2 {
		t.Fatalf("lowest-rated reviews = %+v, error = %v", lowestReviews, err)
	}
	updatedReview, err := reviewsapplication.NewUpdateReviewUseCase(reviews).Execute(ctx, user.ID, profile.ID, titleID, 4, "Updated review.")
	if err != nil || updatedReview.Rating != 4 || updatedReview.Body != "Updated review." {
		t.Fatalf("update review = %+v, error = %v", updatedReview, err)
	}
	if err := reviewsapplication.NewDeleteReviewUseCase(reviews).Execute(ctx, user.ID, profile.ID, titleID); err != nil {
		t.Fatalf("delete integration review: %v", err)
	}
	if _, err := getOwnReview.Execute(ctx, user.ID, profile.ID, titleID); !errors.Is(err, reviewsdomain.ErrReviewNotFound) {
		t.Fatalf("get deleted review error = %v, want %v", err, reviewsdomain.ErrReviewNotFound)
	}

	startSession := playbackapplication.NewStartSessionUseCase(
		playbackpostgres.NewProfileOwnershipAdapter(profiles),
		subscriptionapplication.NewCheckPlaybackEntitlementUseCase(subscriptions),
		playback,
	)
	if _, err := startSession.Execute(ctx, user.ID, profile.ID, playbackdomain.ContentTypeMovie, titleID); !errors.Is(err, playbackdomain.ErrNotEntitled) {
		t.Fatalf("start without subscription error = %v, want %v", err, playbackdomain.ErrNotEntitled)
	}
	if _, err := startSession.Execute(ctx, user.ID, "00000000-0000-4000-8000-000000000000", playbackdomain.ContentTypeMovie, titleID); !errors.Is(err, playbackdomain.ErrProfileNotFound) {
		t.Fatalf("start with unowned profile error = %v, want %v", err, playbackdomain.ErrProfileNotFound)
	}
	planCode := fmt.Sprintf("integration-free-%d", time.Now().UnixNano())
	planBody := fmt.Sprintf(`{"code":%q,"name":"Integration Free","description":"Temporary test plan.","duration_days":30,"can_play":true}`, planCode)
	createPlan := func() *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/subscriptions/plans", strings.NewReader(planBody))
		request.Header.Set("Authorization", "Bearer integration-test-token")
		request.Header.Set("Content-Type", "application/json")
		response := httptest.NewRecorder()
		router.ServeHTTP(response, request)
		return response
	}
	if response := createPlan(); response.Code != http.StatusCreated {
		t.Fatalf("admin create plan status = %d, want %d; body: %s", response.Code, http.StatusCreated, response.Body.String())
	}
	if err := pool.QueryRow(ctx, `SELECT id::text FROM subscription_plans WHERE code = $1`, planCode).Scan(&planID); err != nil {
		t.Fatalf("load created plan id: %v", err)
	}
	if response := createPlan(); response.Code != http.StatusConflict {
		t.Fatalf("duplicate plan status = %d, want %d; body: %s", response.Code, http.StatusConflict, response.Body.String())
	}
	if _, err := subscriptions.Create(ctx, user.ID, planCode); err != nil {
		t.Fatalf("activate free subscription: %v", err)
	}

	session, err := startSession.Execute(ctx, user.ID, profile.ID, playbackdomain.ContentTypeMovie, titleID)
	if err != nil {
		t.Fatalf("start entitled playback session: %v", err)
	}
	if session.StreamURL != streamURL {
		t.Fatalf("playback stream URL = %q, want %q", session.StreamURL, streamURL)
	}
	if err := playbackapplication.NewStopSessionUseCase(playback).Execute(ctx, user.ID, session.ID); err != nil {
		t.Fatalf("stop playback session: %v", err)
	}
	var sessionEnded bool
	if err := pool.QueryRow(ctx, `SELECT ended_at IS NOT NULL FROM playback_sessions WHERE id = $1::uuid`, session.ID).Scan(&sessionEnded); err != nil {
		t.Fatalf("check stopped playback session: %v", err)
	}
	if !sessionEnded {
		t.Fatal("playback session was not marked as ended")
	}

	if err := catalog.ArchiveTitle(ctx, titleID); err != nil {
		t.Fatalf("archive integration title: %v", err)
	}
	if _, err := startSession.Execute(ctx, user.ID, profile.ID, playbackdomain.ContentTypeMovie, titleID); !errors.Is(err, playbackdomain.ErrContentNotFound) {
		t.Fatalf("start archived title error = %v, want %v", err, playbackdomain.ErrContentNotFound)
	}
}

func integrationDatabase(t *testing.T) (context.Context, *pgxpool.Pool, *db.Queries) {
	t.Helper()
	databaseURL := strings.TrimSpace(os.Getenv("CINAMA_TEST_DATABASE_URL"))
	if databaseURL == "" {
		t.Skip("set CINAMA_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	pool, err := postgresplatform.NewPool(ctx, databaseURL)
	if err != nil {
		cancel()
		t.Fatalf("connect to integration database: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		cancel()
	})
	return ctx, pool, db.New(pool)
}
