package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	catalogapplication "github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	catalogpostgres "github.com/goodaarzii/Cinama/internal/modules/catalog/infrastructure/postgres"
	cataloghttp "github.com/goodaarzii/Cinama/internal/modules/catalog/transport/http"
	identitypostgres "github.com/goodaarzii/Cinama/internal/modules/identity/infrastructure/postgres"
	identitysecurity "github.com/goodaarzii/Cinama/internal/modules/identity/infrastructure/security"
	identityhttp "github.com/goodaarzii/Cinama/internal/modules/identity/transport/http"
	libraryapplication "github.com/goodaarzii/Cinama/internal/modules/library/application"
	librarypostgres "github.com/goodaarzii/Cinama/internal/modules/library/infrastructure/postgres"
	libraryhttp "github.com/goodaarzii/Cinama/internal/modules/library/transport/http"
	playbackapplication "github.com/goodaarzii/Cinama/internal/modules/playback/application"
	playbackpostgres "github.com/goodaarzii/Cinama/internal/modules/playback/infrastructure/postgres"
	playbackhttp "github.com/goodaarzii/Cinama/internal/modules/playback/transport/http"
	profilesapplication "github.com/goodaarzii/Cinama/internal/modules/profiles/application"
	profilespostgres "github.com/goodaarzii/Cinama/internal/modules/profiles/infrastructure/postgres"
	profileshttp "github.com/goodaarzii/Cinama/internal/modules/profiles/transport/http"
	reviewsapplication "github.com/goodaarzii/Cinama/internal/modules/reviews/application"
	reviewspostgres "github.com/goodaarzii/Cinama/internal/modules/reviews/infrastructure/postgres"
	reviewshttp "github.com/goodaarzii/Cinama/internal/modules/reviews/transport/http"
	subscriptionapplication "github.com/goodaarzii/Cinama/internal/modules/subscription/application"
	subscriptionpostgres "github.com/goodaarzii/Cinama/internal/modules/subscription/infrastructure/postgres"
	subscriptionhttp "github.com/goodaarzii/Cinama/internal/modules/subscription/transport/http"

	"github.com/goodaarzii/Cinama/internal/platform/config"
	postgresplatform "github.com/goodaarzii/Cinama/internal/platform/postgres"

	identityapplication "github.com/goodaarzii/Cinama/internal/modules/identity/application"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	httptransport "github.com/goodaarzii/Cinama/internal/transport/http"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	// -----------------------------------------
	// 1. Configuration
	// -----------------------------------------

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// -----------------------------------------
	// 2. PostgreSQL connection pool
	// -----------------------------------------

	dbCtx, dbCancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)

	pool, err := postgresplatform.NewPool(
		dbCtx,
		cfg.DatabaseURL(),
	)

	dbCancel()

	if err != nil {
		return fmt.Errorf("initialize postgres: %w", err)
	}

	defer pool.Close()

	slog.Info("postgres connected")

	// -----------------------------------------
	// 3. SQLC
	// -----------------------------------------

	queries := db.New(pool)

	// -----------------------------------------
	// 4. Repository
	// -----------------------------------------

	userRepository := identitypostgres.NewUserRepository(
		queries,
	)
	profileRepository := profilespostgres.NewProfileRepository(queries)
	collectionRepository := librarypostgres.NewCollectionRepository(queries)
	subscriptionRepository := subscriptionpostgres.NewSubscriptionRepository(pool, queries)
	catalogRepository := catalogpostgres.NewCatalogRepository(pool, queries)
	playbackRepository := playbackpostgres.NewPlaybackRepository(queries)
	reviewRepository := reviewspostgres.NewReviewRepository(queries)

	// -----------------------------------------
	// 5. Password hashing
	// -----------------------------------------

	passwordHasher := identitysecurity.NewArgon2idHasher()

	jwtManager, err := identitysecurity.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		cfg.JWTAccessTokenTTL,
	)
	if err != nil {
		log.Fatalf("create JWT manager: %v", err)
	}

	registerUseCase := identityapplication.NewRegisterUseCase(
		userRepository,
		passwordHasher,
	)

	loginUseCase := identityapplication.NewLoginUseCase(
		userRepository,
		passwordHasher,
		jwtManager,
	)
	profileUseCase := identityapplication.NewProfileUseCase(userRepository)
	updateEmailUseCase := identityapplication.NewUpdateEmailUseCase(userRepository)
	changePasswordUseCase := identityapplication.NewChangePasswordUseCase(
		userRepository,
		passwordHasher,
	)

	identityHandler := identityhttp.NewHandler(
		registerUseCase,
		loginUseCase,
		profileUseCase,
		updateEmailUseCase,
		changePasswordUseCase,
	)

	profilesHandler := profileshttp.NewHandler(
		profilesapplication.NewCreateProfileUseCase(profileRepository),
		profilesapplication.NewListProfilesUseCase(profileRepository),
		profilesapplication.NewGetProfileUseCase(profileRepository),
		profilesapplication.NewUpdateProfileUseCase(profileRepository),
		profilesapplication.NewDeleteProfileUseCase(profileRepository),
	)
	libraryHandler := libraryhttp.NewHandler(
		libraryapplication.NewListCollectionUseCase(collectionRepository),
		libraryapplication.NewAddToCollectionUseCase(collectionRepository),
		libraryapplication.NewRemoveFromCollectionUseCase(collectionRepository),
	)
	subscriptionHandler := subscriptionhttp.NewHandler(
		subscriptionapplication.NewListPlansUseCase(subscriptionRepository),
		subscriptionapplication.NewGetMySubscriptionUseCase(subscriptionRepository),
		subscriptionapplication.NewSubscribeUseCase(subscriptionRepository),
		subscriptionapplication.NewCancelSubscriptionUseCase(subscriptionRepository),
	)
	subscriptionAdminHandler := subscriptionhttp.NewAdminHandler(
		subscriptionapplication.NewCreatePlanUseCase(subscriptionRepository),
	)
	playbackHandler := playbackhttp.NewHandler(
		playbackapplication.NewStartSessionUseCase(
			playbackpostgres.NewProfileOwnershipAdapter(profileRepository),
			subscriptionapplication.NewCheckPlaybackEntitlementUseCase(subscriptionRepository),
			playbackRepository,
		),
		playbackapplication.NewStopSessionUseCase(playbackRepository),
	)
	catalogHandler := cataloghttp.NewHandler(
		catalogapplication.NewListTitlesUseCase(catalogRepository),
		catalogapplication.NewGetTitleUseCase(catalogRepository),
		catalogapplication.NewListGenresUseCase(catalogRepository),
		catalogapplication.NewListPeopleUseCase(catalogRepository),
		catalogapplication.NewGetPersonUseCase(catalogRepository),
		catalogapplication.NewListSeasonsUseCase(catalogRepository),
		catalogapplication.NewListEpisodesUseCase(catalogRepository),
		catalogapplication.NewListFeaturedTitlesUseCase(catalogRepository),
	)
	catalogAdminHandler := cataloghttp.NewAdminHandler(cataloghttp.AdminUseCases{
		ListTitles:    catalogapplication.NewListAdminTitlesUseCase(catalogRepository),
		GetTitle:      catalogapplication.NewGetAdminTitleUseCase(catalogRepository),
		ListSeasons:   catalogapplication.NewListAdminSeasonsUseCase(catalogRepository),
		ListEpisodes:  catalogapplication.NewListAdminEpisodesUseCase(catalogRepository),
		CreateTitle:   catalogapplication.NewCreateTitleUseCase(catalogRepository),
		CreateGenre:   catalogapplication.NewCreateGenreUseCase(catalogRepository),
		CreatePerson:  catalogapplication.NewCreatePersonUseCase(catalogRepository),
		CreateSeason:  catalogapplication.NewCreateSeasonUseCase(catalogRepository, catalogRepository),
		CreateEpisode: catalogapplication.NewCreateEpisodeUseCase(catalogRepository, catalogRepository),
		UpdateTitle:   catalogapplication.NewUpdateTitleUseCase(catalogRepository),
		UpdateGenre:   catalogapplication.NewUpdateGenreUseCase(catalogRepository),
		UpdatePerson:  catalogapplication.NewUpdatePersonUseCase(catalogRepository),
		UpdateSeason:  catalogapplication.NewUpdateSeasonUseCase(catalogRepository),
		UpdateEpisode: catalogapplication.NewUpdateEpisodeUseCase(catalogRepository),
		DeleteTitle:   catalogapplication.NewDeleteTitleUseCase(catalogRepository),
		DeleteGenre:   catalogapplication.NewDeleteGenreUseCase(catalogRepository),
		DeletePerson:  catalogapplication.NewDeletePersonUseCase(catalogRepository),
		DeleteSeason:  catalogapplication.NewDeleteSeasonUseCase(catalogRepository),
		DeleteEpisode: catalogapplication.NewDeleteEpisodeUseCase(catalogRepository),
	})
	catalogImageHandler := cataloghttp.NewImageHandler(
		catalogapplication.NewListCatalogImagesUseCase(catalogRepository),
	)
	catalogAdminImageHandler := cataloghttp.NewAdminImageHandler(
		catalogapplication.NewCreateCatalogImageUseCase(catalogRepository),
		catalogapplication.NewUpdateCatalogImageUseCase(catalogRepository),
		catalogapplication.NewDeleteCatalogImageUseCase(catalogRepository),
	)
	reviewsHandler := reviewshttp.NewHandler(
		reviewsapplication.NewListReviewsUseCase(reviewRepository),
		reviewsapplication.NewGetOwnReviewUseCase(reviewRepository),
		reviewsapplication.NewCreateReviewUseCase(reviewRepository),
		reviewsapplication.NewUpdateReviewUseCase(reviewRepository),
		reviewsapplication.NewDeleteReviewUseCase(reviewRepository),
	)

	// -----------------------------------------
	// 8. HTTP router
	// -----------------------------------------

	router := httptransport.NewRouter(
		pool,
		identityHandler,
		profilesHandler,
		libraryHandler,
		subscriptionHandler,
		subscriptionAdminHandler,
		playbackHandler,
		catalogHandler,
		catalogAdminHandler,
		catalogImageHandler,
		catalogAdminImageHandler,
		reviewsHandler,
		jwtManager,
		userRepository,
	)

	// -----------------------------------------
	// 9. HTTP server
	// -----------------------------------------

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// -----------------------------------------
	// 10. Start HTTP server
	// -----------------------------------------

	serverErrors := make(chan error, 1)

	go func() {
		slog.Info(
			"http server starting",
			"address", cfg.HTTPAddr,
			"environment", cfg.AppEnv,
		)

		serverErrors <- server.ListenAndServe()
	}()

	// -----------------------------------------
	// 11. Wait for shutdown signal
	// -----------------------------------------

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}

		return nil

	case <-shutdownCtx.Done():
		slog.Info("shutdown signal received")
	}

	// -----------------------------------------
	// 12. Graceful shutdown
	// -----------------------------------------

	ctx, cancel := context.WithTimeout(
		context.Background(),
		cfg.ShutdownTimeout,
	)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		_ = server.Close()

		return fmt.Errorf(
			"graceful shutdown: %w",
			err,
		)
	}

	slog.Info("http server stopped")

	return nil
}
