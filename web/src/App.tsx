import { useCallback, useEffect, useRef, useState, type FormEvent, type ReactNode } from "react";
import { api, ApiError, type Episode, type Genre, type Person, type PlaybackSession, type Profile, type Review, type SavedTitle, type Season, type SubscriptionStatus, type Title, type User } from "./api";
import AdminPanel from "./AdminPanel";

type Collection = "favorites" | "watchlist";
type Page = "discover" | "movies" | "series" | "favorites" | "watchlist" | "profile" | "admin";
type Intent =
  | { kind: "play"; contentType: "movie" | "episode"; contentID: string; title: string }
  | { kind: "collection"; collection: Collection; titleID: string }
  | { kind: "library"; collection: Collection }
  | { kind: "profile" };
type Modal = "auth" | "subscribe" | "profiles" | "player" | null;

const tokenStorageKey = "cinama:access-token";

export default function App() {
  const [token, setToken] = useState<string | null>(null);
  const [user, setUser] = useState<User | null>(null);
  const [selectedProfile, setSelectedProfile] = useState<Profile | null>(null);
  const [page, setPage] = useState<Page>(() => window.location.pathname === "/admin" ? "admin" : "discover");
  const [titles, setTitles] = useState<Title[]>([]);
  const [featuredTitles, setFeaturedTitles] = useState<Title[]>([]);
  const [genres, setGenres] = useState<Genre[]>([]);
  const [genresLoading, setGenresLoading] = useState(true);
  const [genresError, setGenresError] = useState("");
  const [genresReloadKey, setGenresReloadKey] = useState(0);
  const [recentTitles, setRecentTitles] = useState<Title[]>([]);
  const [recentLoading, setRecentLoading] = useState(true);
  const [recentError, setRecentError] = useState("");
  const [recentReloadKey, setRecentReloadKey] = useState(0);
  const [search, setSearch] = useState("");
  const [genreFilter, setGenreFilter] = useState("");
  const [titleSort, setTitleSort] = useState<"release_date" | "created_at">("release_date");
  const [activePage, setActivePage] = useState(1);
  const [reloadKey, setReloadKey] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [loadingTitles, setLoadingTitles] = useState(true);
  const [catalogError, setCatalogError] = useState("");
  const [detail, setDetail] = useState<Title | null>(null);
  const [detailLoading, setDetailLoading] = useState(false);
  const [selectedPersonID, setSelectedPersonID] = useState<string | null>(null);
  const [personDetail, setPersonDetail] = useState<Person | null>(null);
  const [personLoading, setPersonLoading] = useState(false);
  const [personError, setPersonError] = useState("");
  const [personReloadKey, setPersonReloadKey] = useState(0);
  const [seasons, setSeasons] = useState<Season[]>([]);
  const [seasonsLoading, setSeasonsLoading] = useState(false);
  const [episodesBySeason, setEpisodesBySeason] = useState<Record<string, Episode[]>>({});
  const [expandedSeason, setExpandedSeason] = useState<string | null>(null);
  const [favorites, setFavorites] = useState<SavedTitle[]>([]);
  const [watchlist, setWatchlist] = useState<SavedTitle[]>([]);
  const [profiles, setProfiles] = useState<Profile[]>([]);
  const [subscriptionStatus, setSubscriptionStatus] = useState<SubscriptionStatus | null>(null);
  const [subscriptionLoading, setSubscriptionLoading] = useState(false);
  const [modal, setModal] = useState<Modal>(null);
  const [intent, setIntent] = useState<Intent | null>(null);
  const [playbackSession, setPlaybackSession] = useState<PlaybackSession | null>(null);
  const [playbackTitle, setPlaybackTitle] = useState("");
  const [busy, setBusy] = useState(false);
  const [toast, setToast] = useState("");
  const [authReady, setAuthReady] = useState(false);

  useEffect(() => {
    let active = true;
    const savedToken = localStorage.getItem(tokenStorageKey);
    if (!savedToken) {
      setAuthReady(true);
      return () => {
        active = false;
      };
    }

    api.me(savedToken)
      .then(async (account) => {
        if (!active) return;
        setToken(savedToken);
        setUser(account);
        const savedProfileID = localStorage.getItem(`cinama:profile:${account.id}`);
        if (!savedProfileID) return;
        try {
          const { profiles: accountProfiles } = await api.listProfiles(savedToken);
          if (!active) return;
          const profile = accountProfiles.find((item) => item.id === savedProfileID);
          if (profile) {
            setProfiles(accountProfiles);
            setSelectedProfile(profile);
            await refreshCollections(savedToken, profile.id, active);
          } else {
            localStorage.removeItem(`cinama:profile:${account.id}`);
          }
        } catch {
          localStorage.removeItem(`cinama:profile:${account.id}`);
        }
      })
      .catch(() => {
        localStorage.removeItem(tokenStorageKey);
      })
      .finally(() => {
        if (active) setAuthReady(true);
      });

    return () => {
      active = false;
    };
  }, []);

  useEffect(() => {
    function syncPage() {
      setPage(window.location.pathname === "/admin" ? "admin" : "discover");
      setDetail(null);
    }
    window.addEventListener("popstate", syncPage);
    return () => window.removeEventListener("popstate", syncPage);
  }, []);

  useEffect(() => {
    if (selectedPersonID || page === "favorites" || page === "watchlist" || page === "profile" || page === "admin" || (page === "discover" && !search.trim() && !genreFilter && titleSort === "release_date")) {
      setLoadingTitles(false);
      return;
    }
    let active = true;
    const timer = window.setTimeout(() => {
      setLoadingTitles(true);
      setCatalogError("");
      api
        .listTitles({
          q: search.trim(),
          type: page === "movies" || page === "series" ? (page === "movies" ? "movie" : "series") : undefined,
          genre: genreFilter,
          sort: titleSort,
          page: activePage,
        })
        .then((result) => {
          if (!active) return;
          setTitles((current) => (activePage === 1 ? result.titles : [...current, ...result.titles]));
          setTotalPages(result.pagination.total_pages);
        })
        .catch((error: unknown) => {
          if (active) setCatalogError(errorMessage(error));
        })
        .finally(() => {
          if (active) setLoadingTitles(false);
        });
    }, search ? 220 : 0);

    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, [activePage, genreFilter, page, reloadKey, search, selectedPersonID, titleSort]);

  useEffect(() => {
    let active = true;
    setGenresLoading(true);
    setGenresError("");
    api.listGenres().then((result) => {
      if (active) setGenres(result.genres);
    }).catch((error: unknown) => {
      if (active) setGenresError(errorMessage(error));
    }).finally(() => {
      if (active) setGenresLoading(false);
    });
    return () => {
      active = false;
    };
  }, [genresReloadKey]);

  useEffect(() => {
    if (page === "admin") return;
    let active = true;
    api.listFeaturedTitles(20)
      .then((result) => { if (active) setFeaturedTitles(result.titles); })
      .catch(() => { if (active) setFeaturedTitles([]); });
    return () => { active = false; };
  }, [page]);

  useEffect(() => {
    if (page !== "discover" || search.trim() || genreFilter) return;
    let active = true;
    setRecentLoading(true);
    setRecentError("");
    api.listTitles({ sort: "created_at", page: 1, pageSize: 9 })
      .then((result) => { if (active) setRecentTitles(result.titles); })
      .catch((error: unknown) => { if (active) setRecentError(errorMessage(error)); })
      .finally(() => { if (active) setRecentLoading(false); });
    return () => { active = false; };
  }, [genreFilter, page, recentReloadKey, search]);

  useEffect(() => {
    if (!detail || detail.type !== "series") {
      setSeasons([]);
      setEpisodesBySeason({});
      setExpandedSeason(null);
      setSeasonsLoading(false);
      return;
    }

    let active = true;
    setSeasons([]);
    setEpisodesBySeason({});
    setSeasonsLoading(true);
    api.listSeasons(detail.id).then(({ seasons: result }) => {
      if (active) setSeasons(result);
    }).catch((error: unknown) => {
      if (active) showToast(errorMessage(error));
    }).finally(() => {
      if (active) setSeasonsLoading(false);
    });
    return () => {
      active = false;
    };
  }, [detail?.id, detail?.type]);

  useEffect(() => {
    if (!selectedPersonID) {
      setPersonDetail(null);
      setPersonLoading(false);
      setPersonError("");
      return;
    }
    let active = true;
    setPersonLoading(true);
    setPersonError("");
    api.getPerson(selectedPersonID)
      .then((result) => { if (active) setPersonDetail(result); })
      .catch((error: unknown) => { if (active) setPersonError(errorMessage(error)); })
      .finally(() => { if (active) setPersonLoading(false); });
    return () => { active = false; };
  }, [personReloadKey, selectedPersonID]);

  useEffect(() => {
    if (page !== "profile" || !token) {
      setSubscriptionStatus(null);
      setSubscriptionLoading(false);
      return;
    }
    let active = true;
    setSubscriptionLoading(true);
    api.subscription(token)
      .then((result) => { if (active) setSubscriptionStatus(result); })
      .catch(() => { if (active) setSubscriptionStatus(null); })
      .finally(() => { if (active) setSubscriptionLoading(false); });
    return () => { active = false; };
  }, [page, token]);

  function showToast(message: string) {
    setToast(message);
    window.setTimeout(() => setToast(""), 3600);
  }

  const notifyAdmin = useCallback((message: string) => {
    setToast(message);
    window.setTimeout(() => setToast(""), 3600);
  }, []);

  function openTitle(title: Title) {
    setSelectedPersonID(null);
    setDetailLoading(true);
    setDetail(title);
    window.scrollTo({ top: 0, behavior: "smooth" });
    api.getTitle(title.id)
      .then(setDetail)
      .catch((error: unknown) => showToast(errorMessage(error)))
      .finally(() => setDetailLoading(false));
  }

  function openPerson(personID: string) {
    setSelectedPersonID(personID);
    setPersonDetail(null);
    setPersonError("");
    window.scrollTo({ top: 0, behavior: "smooth" });
  }

  async function loadCollectionData(authToken: string, profileID: string) {
    const [favoriteData, watchlistData] = await Promise.all([
      api.listCollection(authToken, profileID, "favorites"),
      api.listCollection(authToken, profileID, "watchlist"),
    ]);
    setFavorites(favoriteData.titles);
    setWatchlist(watchlistData.titles);
  }

  async function refreshCollections(authToken: string, profileID: string, active = true) {
    try {
      const [favoriteData, watchlistData] = await Promise.all([
        api.listCollection(authToken, profileID, "favorites"),
        api.listCollection(authToken, profileID, "watchlist"),
      ]);
      if (active) {
        setFavorites(favoriteData.titles);
        setWatchlist(watchlistData.titles);
      }
    } catch {
      // A stale profile selection is cleared when the viewer next opens profile selection.
    }
  }

  async function openProfilePicker(nextIntent: Intent | null, authToken = token) {
    if (!authToken) {
      setIntent(nextIntent);
      setModal("auth");
      return;
    }
    setIntent(nextIntent);
    setBusy(true);
    try {
      const result = await api.listProfiles(authToken);
      setProfiles(result.profiles);
      setModal("profiles");
    } catch (error) {
      showToast(errorMessage(error));
    } finally {
      setBusy(false);
    }
  }

  async function beginIntent(nextIntent: Intent, authToken = token) {
    setIntent(nextIntent);
    if (!authToken) {
      setModal("auth");
      return;
    }

    if (nextIntent.kind === "play") {
      setBusy(true);
      try {
        const subscription = await api.subscription(authToken);
        if (!subscription.has_playback_access) {
          setModal("subscribe");
          return;
        }
      } catch (error) {
        showToast(errorMessage(error));
        return;
      } finally {
        setBusy(false);
      }
    }

    if (nextIntent.kind === "profile") {
      if (selectedProfile) {
        setPage("profile");
        return;
      }
      await openProfilePicker(nextIntent, authToken);
      return;
    }

    if (nextIntent.kind === "collection" && selectedProfile) {
      await toggleCollection(nextIntent, authToken, selectedProfile.id);
      return;
    }
    if (nextIntent.kind === "library" && selectedProfile) {
      setPage(nextIntent.collection);
      return;
    }
    await openProfilePicker(nextIntent, authToken);
  }

  async function handleAuthenticated(login: { access_token: string; user: User }) {
    const authToken = login.access_token;
    setToken(authToken);
    setUser(login.user);
    localStorage.setItem(tokenStorageKey, authToken);
    const savedProfileID = localStorage.getItem(`cinama:profile:${login.user.id}`);
    if (savedProfileID) {
      try {
        const { profiles: accountProfiles } = await api.listProfiles(authToken);
        const profile = accountProfiles.find((item) => item.id === savedProfileID);
        if (profile) {
          setProfiles(accountProfiles);
          setSelectedProfile(profile);
          await loadCollectionData(authToken, profile.id);
        }
      } catch {
        localStorage.removeItem(`cinama:profile:${login.user.id}`);
      }
    }
    setModal(null);
    if (intent) await beginIntent(intent, authToken);
  }

  async function handleProfileSelected(profile: Profile) {
    if (!token || !user) return;
    setBusy(true);
    try {
      const selected = await api.selectProfile(token, profile.id);
      setSelectedProfile(selected);
      localStorage.setItem(`cinama:profile:${user.id}`, selected.id);
      await loadCollectionData(token, selected.id);
      setModal(null);
      const currentIntent = intent;
      if (!currentIntent) return;
      if (currentIntent.kind === "play") {
        await startPlayback(currentIntent, token, selected.id);
      } else if (currentIntent.kind === "collection") {
        await toggleCollection(currentIntent, token, selected.id);
      } else if (currentIntent.kind === "profile") {
        setPage("profile");
      } else {
        setPage(currentIntent.collection);
      }
    } catch (error) {
      showToast(errorMessage(error));
    } finally {
      setBusy(false);
    }
  }

  async function handleProfileCreated(name: string) {
    if (!token) return;
    setBusy(true);
    try {
      const profile = await api.createProfile(token, name);
      setProfiles((current) => [...current, profile]);
      await handleProfileSelected(profile);
    } catch (error) {
      showToast(errorMessage(error));
    } finally {
      setBusy(false);
    }
  }

  async function toggleCollection(action: Extract<Intent, { kind: "collection" }>, authToken: string, profileID: string) {
    try {
      const current = await api.listCollection(authToken, profileID, action.collection);
      const existing = current.titles.some((item) => item.id === action.titleID);
      if (existing) {
        await api.removeFromCollection(authToken, profileID, action.titleID, action.collection);
        showToast(action.collection === "favorites" ? "Removed from favourites" : "Removed from your watchlist");
      } else {
        await api.addToCollection(authToken, profileID, action.titleID, action.collection);
        showToast(action.collection === "favorites" ? "Added to favourites" : "Added to your watchlist");
      }
      await loadCollectionData(authToken, profileID);
    } catch (error) {
      showToast(errorMessage(error));
    }
    setIntent(null);
  }

  async function startPlayback(action: Extract<Intent, { kind: "play" }>, authToken: string, profileID: string) {
    setBusy(true);
    try {
      const session = await api.startPlayback(authToken, profileID, action.contentType, action.contentID);
      setPlaybackSession(session);
      setPlaybackTitle(action.title);
      setModal("player");
    } catch (error) {
      showToast(errorMessage(error));
    } finally {
      setBusy(false);
    }
  }

  async function activateFreePlan() {
    if (!token) return;
    setBusy(true);
    try {
      const result = await api.activateFreePlan(token);
      setSubscriptionStatus({ has_playback_access: true, subscription: result.subscription });
      showToast("Your 30-day demo pass is active");
      const currentIntent = intent;
      if (currentIntent?.kind === "play") await openProfilePicker(currentIntent, token);
      else {
        setModal(null);
        setIntent(null);
      }
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) {
        try {
          const status = await api.subscription(token);
          setSubscriptionStatus(status);
          if (status.has_playback_access) {
            if (intent?.kind === "play") await openProfilePicker(intent, token);
            else {
              showToast("Your free demo plan is already active");
              setModal(null);
              setIntent(null);
            }
            return;
          }
        } catch {
          // Display the original subscription error below.
        }
      }
      showToast(errorMessage(error));
    } finally {
      setBusy(false);
    }
  }

  async function stopPlayback() {
    if (token && playbackSession) {
      try {
        await api.stopPlayback(token, playbackSession.id);
      } catch {
        // Closing the player should remain possible if the session has already expired.
      }
    }
    setPlaybackSession(null);
    setModal(null);
  }

  function selectPage(nextPage: Page) {
    setSelectedPersonID(null);
    setDetail(null);
    setTitleSort("release_date");
    if (nextPage === "admin") {
      if (window.location.pathname !== "/admin") window.history.pushState({}, "", "/admin");
      setPage("admin");
      return;
    }
    if (window.location.pathname === "/admin") window.history.pushState({}, "", "/");
    if (nextPage === "profile") {
      void beginIntent({ kind: "profile" });
      return;
    }
    if (nextPage === "favorites" || nextPage === "watchlist") {
      void beginIntent({ kind: "library", collection: nextPage });
      return;
    }
    setPage(nextPage);
    setActivePage(1);
    setTitles([]);
    setGenreFilter("");
  }

  function signOut() {
    localStorage.removeItem(tokenStorageKey);
    if (user) localStorage.removeItem(`cinama:profile:${user.id}`);
    if (window.location.pathname === "/admin") window.history.replaceState({}, "", "/");
    setToken(null); setUser(null); setSelectedProfile(null); setSelectedPersonID(null); setFavorites([]); setWatchlist([]); setPage("discover");
  }

  function handleSearch(value: string) {
    setDetail(null);
    setSearch(value);
    setTitleSort("release_date");
    setActivePage(1);
    setTitles([]);
  }

  const visibleTitles = page === "favorites" ? favorites : page === "watchlist" ? watchlist : titles;
  const selectedGenre = genres.find((genre) => genre.slug === genreFilter);
  const activeTitle = titles[0];
  const featuredSlides = featuredTitles.length > 0 ? featuredTitles : activeTitle ? [activeTitle] : [];
  const isFiltering = Boolean(search.trim() || genreFilter || page === "movies" || page === "series" || titleSort !== "release_date");
  const isHomeFeed = page === "discover" && !isFiltering;

  return (
    <div className="app-shell">
      <header className="topbar">
        <a className="brand" href="#home" onClick={(event) => { event.preventDefault(); selectPage("discover"); }} aria-label="Cinama home">
          <BrandLogo />
        </a>
        <nav className="main-nav" aria-label="Main navigation">
          <NavButton active={page === "discover"} onClick={() => selectPage("discover")}>Discover</NavButton>
          <NavButton active={page === "movies"} onClick={() => selectPage("movies")}>Movies</NavButton>
          <NavButton active={page === "series"} onClick={() => selectPage("series")}>Series</NavButton>
          <NavButton active={page === "profile"} onClick={() => selectPage("profile")}>Profile</NavButton>
          {user?.role === "admin" && <NavButton active={page === "admin"} onClick={() => selectPage("admin")}>Admin</NavButton>}
        </nav>
        <div className="header-actions">
          {page !== "admin" && <label className="search-box" aria-label="Search movies and series">
            <Icon name="search" size={18} />
            <input value={search} onChange={(event) => handleSearch(event.target.value)} placeholder="Search titles..." />
            {search && <button className="icon-button search-clear" onClick={() => handleSearch("")} aria-label="Clear search"><Icon name="close" size={15} /></button>}
          </label>}
          {user ? (
            <div className="account-actions">
              <button className="profile-chip" onClick={() => void openProfilePicker(null)} title="Switch profile">
                <span className="avatar-mini">{selectedProfile?.name.slice(0, 1).toUpperCase() ?? <Icon name="user" size={16} />}</span>
                <span className="profile-chip-name">{selectedProfile?.name ?? "Choose profile"}</span>
                <Icon name="chevron" size={14} />
              </button>
              <button className="icon-button logout-button" onClick={signOut} aria-label="Sign out" title="Sign out"><Icon name="logout" size={17} /></button>
            </div>
          ) : (
            <button className="button button-outline sign-in-button" onClick={() => { setIntent(null); setModal("auth"); }}>Sign in</button>
          )}
        </div>
      </header>

      <main>
        <div className="demo-banner"><span className="demo-dot" /> A little cinema, a lot of learning <span className="demo-divider">·</span> <strong>Demo project</strong></div>

        {page === "admin" ? (
          user?.role === "admin" && token ? <AdminPanel token={token} onBack={() => selectPage("discover")} onSignOut={signOut} onNotify={notifyAdmin} /> : <section className="admin-access-denied"><p className="eyebrow">RESTRICTED AREA</p><h1>Admin access required</h1><p>This catalog studio is only available to accounts with the admin role.</p><div>{!user ? <button className="button button-primary" onClick={() => { setIntent(null); setModal("auth"); }}>Sign in</button> : <button className="button button-outline" onClick={() => selectPage("discover")}>Back to Cinama</button>}</div></section>
        ) : selectedPersonID ? personLoading ? (
          <section className="person-page person-loading"><span className="spinner" /><p>Loading cast and crew details…</p></section>
        ) : personDetail ? (
          <PersonDetails person={personDetail} onBack={() => setSelectedPersonID(null)} onOpenTitle={openTitle} />
        ) : (
          <section className="person-page person-error"><p className="eyebrow">CAST &amp; CREW</p><h1>We couldn’t load this profile</h1><p>{personError || "This person may no longer be in the catalog."}</p><div><button className="button button-outline" onClick={() => setSelectedPersonID(null)}>Back to title</button><button className="button button-primary" onClick={() => setPersonReloadKey((current) => current + 1)}>Try again</button></div></section>
        ) : detail ? (
          <TitleDetails key={detail.id} title={detail} token={token} profile={selectedProfile} loading={detailLoading || seasonsLoading} seasons={seasons} episodesBySeason={episodesBySeason} expandedSeason={expandedSeason} onExpandSeason={async (season) => {
            if (expandedSeason === season.id) { setExpandedSeason(null); return; }
            setExpandedSeason(season.id);
            if (!episodesBySeason[season.id]) {
              try {
                const result = await api.listEpisodes(season.id);
                setEpisodesBySeason((current) => ({ ...current, [season.id]: result.episodes }));
              } catch (error) { showToast(errorMessage(error)); }
            }
          }} onClose={() => setDetail(null)} onOpenTitle={openTitle} onOpenPerson={openPerson} onPlay={(title) => startTitlePlay(title, beginIntent)} onPlayEpisode={(episode) => void beginIntent({ kind: "play", contentType: "episode", contentID: episode.id, title: `${detail.title} · ${episode.title}` })} onSave={(titleID, collection) => void beginIntent({ kind: "collection", titleID, collection })} onSignInToReview={() => { setIntent(null); setModal("auth"); }} onChooseProfile={() => void openProfilePicker(null)} favorites={favorites} watchlist={watchlist} />
        ) : page === "profile" && user && selectedProfile ? (
          <ProfileDashboard
            profile={selectedProfile}
            user={user}
            profiles={profiles}
            favorites={favorites}
            watchlist={watchlist}
            subscription={subscriptionStatus}
            subscriptionLoading={subscriptionLoading}
            onActivatePlan={() => void activateFreePlan()}
            onSwitchProfile={() => void openProfilePicker(null)}
            onBrowse={() => selectPage("discover")}
            onOpenTitle={openTitle}
            onPlay={(title) => startTitlePlay(title, beginIntent)}
            onSave={(titleID, collection) => void beginIntent({ kind: "collection", titleID, collection })}
          />
        ) : (
          <>
        {page === "discover" && !isFiltering && featuredSlides.length > 0 && <FeaturedHero
          titles={featuredSlides}
          curated={featuredTitles.length > 0}
          onOpenTitle={openTitle}
          onPlayTitle={(title) => startTitlePlay(title, beginIntent)}
        />}

        {isHomeFeed ? (
          <GenreHomeFeed
            genres={genres}
            genresLoading={genresLoading}
            genresError={genresError}
            onRetryGenres={() => setGenresReloadKey((current) => current + 1)}
            recentTitles={recentTitles}
            recentLoading={recentLoading}
            recentError={recentError}
            onRetryRecent={() => setRecentReloadKey((current) => current + 1)}
            onShowAllRecent={() => {
              setDetail(null);
              setSearch("");
              setGenreFilter("");
              setTitleSort("created_at");
              setActivePage(1);
              setTitles([]);
              window.scrollTo({ top: 0, behavior: "smooth" });
            }}
            onShowAll={(genre) => {
              setDetail(null);
              setSearch("");
              setGenreFilter(genre.slug);
              setTitleSort("release_date");
              setActivePage(1);
              setTitles([]);
              window.scrollTo({ top: 0, behavior: "smooth" });
            }}
            onOpenTitle={openTitle}
            onPlay={(title) => startTitlePlay(title, beginIntent)}
            onSave={(titleID, collection) => void beginIntent({ kind: "collection", titleID, collection })}
            favorites={favorites}
            watchlist={watchlist}
          />
        ) : (
        <section className={`catalog-section ${page === "discover" && !isFiltering && featuredSlides.length > 0 ? "catalog-after-hero" : "catalog-compact"}`}>
          <div className="section-heading">
            <div>
              <p className="eyebrow">{page === "favorites" || page === "watchlist" ? "YOUR COLLECTION" : isFiltering ? "FIND YOUR NEXT WATCH" : "THE CINAMA COLLECTION"}</p>
              <h2>{sectionTitle(page, search, selectedGenre?.name, titleSort)}</h2>
              <p className="section-subtitle">{sectionDescription(page, visibleTitles.length, user !== null, selectedGenre?.name, titleSort)}</p>
            </div>
            {page === "favorites" || page === "watchlist" ? (
              <div className="collection-switcher">
                <button className={page === "favorites" ? "collection-tab selected" : "collection-tab"} onClick={() => selectPage("favorites")}>Favourites</button>
                <button className={page === "watchlist" ? "collection-tab selected" : "collection-tab"} onClick={() => selectPage("watchlist")}>Watchlist</button>
              </div>
            ) : null}
          </div>

          {page !== "favorites" && page !== "watchlist" && genres.length > 0 && (
            <div className="genre-row" aria-label="Filter by genre">
              <button className={!genreFilter ? "genre-chip active" : "genre-chip"} onClick={() => { setGenreFilter(""); setActivePage(1); setTitles([]); }}>All genres</button>
              {genres.slice(0, 10).map((genre) => (
                <button key={genre.id} className={genreFilter === genre.slug ? "genre-chip active" : "genre-chip"} onClick={() => { setGenreFilter(genreFilter === genre.slug ? "" : genre.slug); setActivePage(1); setTitles([]); }}>{genre.name}</button>
              ))}
            </div>
          )}

          {catalogError && page !== "favorites" && page !== "watchlist" ? (
            <div className="state-panel"><span className="state-icon"><Icon name="signal" size={24} /></span><h3>We couldn’t load the collection</h3><p>{catalogError}</p><button className="button button-outline" onClick={() => { setCatalogError(""); setReloadKey((current) => current + 1); }}>Try again</button></div>
          ) : null}

          {page === "favorites" || page === "watchlist" ? (
            visibleTitles.length > 0 ? <TitleGrid titles={visibleTitles} onOpen={openTitle} onPlay={(title) => startTitlePlay(title, beginIntent)} onSave={(titleID, collection) => void beginIntent({ kind: "collection", titleID, collection })} favorites={favorites} watchlist={watchlist} /> : (
              <div className="empty-collection"><div className="empty-orbit"><Icon name={page === "favorites" ? "heart" : "bookmark"} size={29} /></div><h3>{user ? "Your list is ready for a first pick" : "Your personal collection starts here"}</h3><p>{user ? "Save films and series while browsing, and they’ll be waiting here." : "Sign in to keep your own favourites and watchlist."}</p>{user ? <button className="button button-primary" onClick={() => selectPage("discover")}>Explore the catalog <Icon name="arrow" size={16} /></button> : <button className="button button-primary" onClick={() => { setIntent({ kind: "library", collection: page }); setModal("auth"); }}>Sign in to continue</button>}</div>
            )
          ) : (
            <>
              {loadingTitles && titles.length === 0 ? <TitleSkeletons /> : null}
              {!loadingTitles && !catalogError && titles.length === 0 ? <div className="empty-results"><div className="empty-orbit"><Icon name="search" size={27} /></div><h3>No titles found</h3><p>Try a different title or remove a filter.</p><button className="button button-outline" onClick={() => { handleSearch(""); setGenreFilter(""); setPage("discover"); }}>Clear filters</button></div> : null}
              {titles.length > 0 && <TitleGrid titles={titles} onOpen={openTitle} onPlay={(title) => startTitlePlay(title, beginIntent)} onSave={(titleID, collection) => void beginIntent({ kind: "collection", titleID, collection })} favorites={favorites} watchlist={watchlist} />}
              {loadingTitles && titles.length > 0 && <div className="load-more-state"><span className="spinner" /> Loading more stories…</div>}
              {!loadingTitles && activePage < totalPages && titles.length > 0 && <div className="load-more-wrap"><button className="button button-outline load-more" onClick={() => setActivePage((current) => current + 1)}>Show more films <Icon name="chevron-down" size={16} /></button></div>}
            </>
          )}
        </section>
        )}
          </>
        )}
      </main>

      <footer className="footer"><BrandLogo compact /><span>Made for movie nights, built as a learning project.</span><a href="http://localhost:8080/docs" target="_blank" rel="noreferrer">API docs <Icon name="external" size={13} /></a></footer>

      {modal === "auth" && <AuthDialog onClose={() => { setModal(null); setIntent(null); }} onAuthenticated={handleAuthenticated} />}
      {modal === "subscribe" && <SubscribeDialog busy={busy} onClose={() => { setModal(null); setIntent(null); }} onActivate={() => void activateFreePlan()} />}
      {modal === "profiles" && <ProfileDialog profiles={profiles} busy={busy} onClose={() => { setModal(null); setIntent(null); }} onSelect={(profile) => void handleProfileSelected(profile)} onCreate={(name) => void handleProfileCreated(name)} />}
      {modal === "player" && playbackSession && <PlayerDialog session={playbackSession} title={playbackTitle} onClose={() => void stopPlayback()} />}
      {busy && modal !== "player" && <div className="busy-indicator" aria-label="Loading"><span className="spinner" /></div>}
      {toast && <div className="toast" role="status"><span className="toast-mark"><Icon name="check" size={15} /></span>{toast}</div>}
      {!authReady && <div className="auth-restoring"><span className="spinner" /> Restoring your session</div>}
    </div>
  );
}

function startTitlePlay(title: Title, beginIntent: (intent: Intent) => Promise<void> | void) {
  if (title.type === "movie") {
    void beginIntent({ kind: "play", contentType: "movie", contentID: title.id, title: title.title });
  }
}

function sectionTitle(page: Page, search: string, genreName?: string, titleSort = "release_date") {
  if (page === "favorites") return "Favourites";
  if (page === "watchlist") return "Your watchlist";
  if (search.trim()) return `Results for “${search.trim()}”`;
  if (genreName) return `${genreName} collection`;
  if (titleSort === "created_at") return "Recently added";
  if (page === "movies") return "Films worth the evening";
  if (page === "series") return "Stories that stay with you";
  return "Find something unforgettable";
}

function sectionDescription(page: Page, count: number, authenticated: boolean, genreName?: string, titleSort = "release_date") {
  if (page === "favorites" || page === "watchlist") return authenticated ? "Just for your selected profile." : "A space for the stories you want to keep close.";
  if (genreName) return `Browse the full collection of ${genreName.toLowerCase()} movies and series.`;
  if (titleSort === "created_at") return "The latest titles added to the Cinama catalog.";
  if (page === "movies") return "A hand-picked place to start your next movie night.";
  if (page === "series") return "Settle in with a series you’ll want to keep watching.";
  return count ? "Thoughtful picks for the next time you press play." : "Browse a growing library of films and series.";
}

function releaseYear(value?: string) {
  const year = value?.slice(0, 4) ?? "";
  return /^\d{4}$/.test(year) ? year : "";
}

function safeCssURL(value: string) {
  return value.replace(/["\\\n\r]/g, "");
}

function errorMessage(error: unknown) {
  return error instanceof Error ? error.message : "Something went wrong. Please try again.";
}

function BrandLogo({ compact = false }: { compact?: boolean }) {
  const [failed, setFailed] = useState(false);
  return failed ? (
    <span className={compact ? "brand-fallback brand-fallback-compact" : "brand-fallback"}><span className="brand-symbol">C</span>{!compact && <span className="brand-name">CINAMA<span className="brand-period">.</span></span>}</span>
  ) : <img className={compact ? "brand-image brand-image-compact" : "brand-image"} src="/logo-one.svg" alt="Cinama" onError={() => setFailed(true)} />;
}

function FeaturedHero({ titles, curated, onOpenTitle, onPlayTitle }: {
  titles: Title[];
  curated: boolean;
  onOpenTitle: (title: Title) => void;
  onPlayTitle: (title: Title) => void;
}) {
  const [activeIndex, setActiveIndex] = useState(0);
  const [paused, setPaused] = useState(false);

  useEffect(() => setActiveIndex(0), [titles]);
  useEffect(() => {
    if (paused || titles.length < 2) return;
    const timer = window.setInterval(() => setActiveIndex((current) => (current + 1) % titles.length), 5000);
    return () => window.clearInterval(timer);
  }, [paused, titles.length]);

  const title = titles[activeIndex] ?? titles[0];
  if (!title) return null;
  const backdropURL = title.backdrop_url || title.poster_url;
  const style = backdropURL ? {
    backgroundImage: `linear-gradient(90deg, rgba(7,15,43,.98) 0%, rgba(7,15,43,.84) 38%, rgba(7,15,43,.22) 100%), linear-gradient(0deg, #070f2b 0%, transparent 36%), url("${safeCssURL(backdropURL)}")`,
  } : undefined;

  function showSlide(index: number) {
    setActiveIndex((index + titles.length) % titles.length);
  }

  return <section
    className="hero featured-hero"
    style={style}
    aria-label="Featured titles"
    aria-roledescription="carousel"
    onMouseEnter={() => setPaused(true)}
    onMouseLeave={() => setPaused(false)}
    onFocus={() => setPaused(true)}
    onBlur={(event) => { if (!(event.relatedTarget instanceof Node) || !event.currentTarget.contains(event.relatedTarget)) setPaused(false); }}
  >
    <div className="hero-content" key={title.id}>
      <div className="hero-kicker"><span className="kicker-line" /> {curated ? "FEATURED BY CINAMA" : "YOUR NEXT FAVORITE STORY"}</div>
      <h1>{title.title}</h1>
      <div className="hero-meta">
        <span className="content-tag">{title.type === "movie" ? "FILM" : "SERIES"}</span>
        {releaseYear(title.release_date) && <span>{releaseYear(title.release_date)}</span>}
        {title.maturity_rating && <span className="rating-tag">{title.maturity_rating}</span>}
        {title.runtime_minutes && <span>{title.runtime_minutes} min</span>}
      </div>
      <p>{title.description || "A story waiting to be discovered."}</p>
      <div className="hero-actions">
        <button className="button button-primary button-play" onClick={() => title.type === "movie" ? onPlayTitle(title) : onOpenTitle(title)}><Icon name={title.type === "movie" ? "play" : "episodes"} size={17} fill={title.type === "movie"} /> {title.type === "movie" ? "Play" : "Explore episodes"}</button>
        <button className="button button-glass" onClick={() => onOpenTitle(title)}><Icon name="info" size={17} /> More details</button>
      </div>
      <div className="hero-caption"><span className="hero-caption-mark">C</span> {curated ? "A hand-picked story for your next movie night" : "A story from the Cinama collection"}</div>
    </div>
    <div className="hero-index"><span>{String(activeIndex + 1).padStart(2, "0")}</span><i /> {curated ? "FEATURED" : "DISCOVER"}</div>
    {titles.length > 1 && <div className="hero-controls" aria-label="Choose featured title">
      <button type="button" className="hero-arrow" onClick={() => showSlide(activeIndex - 1)} aria-label="Previous featured title">‹</button>
      <div className="hero-dots">{titles.map((item, index) => <button key={item.id} type="button" className={index === activeIndex ? "hero-dot active" : "hero-dot"} onClick={() => showSlide(index)} aria-label={`Show featured title ${index + 1}: ${item.title}`} aria-current={index === activeIndex ? "true" : undefined} />)}</div>
      <button type="button" className="hero-arrow" onClick={() => showSlide(activeIndex + 1)} aria-label="Next featured title">›</button>
    </div>}
  </section>;
}

function NavButton({ active, onClick, children }: { active: boolean; onClick: () => void; children: ReactNode }) {
  return <button className={active ? "nav-link active" : "nav-link"} onClick={onClick}>{children}{active && <span className="nav-indicator" />}</button>;
}

function ProfileDashboard({
  profile,
  user,
  profiles,
  favorites,
  watchlist,
  subscription,
  subscriptionLoading,
  onActivatePlan,
  onSwitchProfile,
  onBrowse,
  onOpenTitle,
  onPlay,
  onSave,
}: {
  profile: Profile;
  user: User;
  profiles: Profile[];
  favorites: SavedTitle[];
  watchlist: SavedTitle[];
  subscription: SubscriptionStatus | null;
  subscriptionLoading: boolean;
  onActivatePlan: () => void;
  onSwitchProfile: () => void;
  onBrowse: () => void;
  onOpenTitle: (title: Title) => void;
  onPlay: (title: Title) => void;
  onSave: (id: string, collection: Collection) => void;
}) {
  const plan = subscription?.subscription;
  const hasActivePlan = Boolean(subscription?.has_playback_access && plan);

  return <section className="profile-page">
    <div className="profile-overview">
      <div className="profile-overview-identity">
        <span className="profile-avatar profile-avatar-large">{profile.name.slice(0, 1).toUpperCase()}</span>
        <div>
          <p className="eyebrow">YOUR CINAMA SPACE</p>
          <h1>{profile.name}</h1>
          <p>One profile, its own favourites and watchlist.</p>
        </div>
      </div>
      <button className="button button-glass" onClick={onSwitchProfile}><Icon name="users" size={16} /> Switch profile</button>
    </div>

    <div className="profile-info-grid">
      <article className="profile-info-card">
        <div className="profile-info-heading"><span className="profile-info-icon"><Icon name="user" size={17} /></span><div><p className="eyebrow">SELECTED PROFILE</p><h2>{profile.name}</h2></div></div>
        <dl>
          <div><dt>Created</dt><dd>{formatDate(profile.created_at)}</dd></div>
          <div><dt>Profiles on this account</dt><dd>{profiles.length}</dd></div>
        </dl>
      </article>
      <article className="profile-info-card">
        <div className="profile-info-heading"><span className="profile-info-icon"><Icon name="users" size={17} /></span><div><p className="eyebrow">ACCOUNT</p><h2>Account details</h2></div></div>
        <dl>
          <div><dt>Email</dt><dd>{user.email}</dd></div>
          <div><dt>Account type</dt><dd>{user.role}</dd></div>
        </dl>
      </article>
    </div>

    <article className="profile-plan-card">
      <span className="profile-plan-icon"><Icon name="spark" size={20} /></span>
      <div className="profile-plan-copy">
        <p className="eyebrow">SUBSCRIPTION PLAN</p>
        <h2>{hasActivePlan ? plan?.plan.name : "Free Demo Plan"}</h2>
        <p>Free playback access for 30 days. This is a demo project—no payment details or billing.</p>
        <div className="profile-plan-perks"><span>Free</span><span>30 days</span><span>No billing</span></div>
      </div>
      <div className="profile-plan-action">
        {subscriptionLoading ? <span className="profile-plan-status">Checking plan…</span> : hasActivePlan ? <>
          <span className="profile-plan-status profile-plan-status-active"><Icon name="check" size={14} /> Active</span>
          <small>Access until {plan ? formatDate(plan.ends_at) : "—"}</small>
        </> : <button className="button button-primary" onClick={onActivatePlan}>Activate free plan <Icon name="arrow" size={15} /></button>}
      </div>
    </article>

    <ProfileCollectionRow
      title="My List"
      description="Films and series saved for another day."
      collection="watchlist"
      titles={watchlist}
      emptyMessage="Your watchlist is waiting for its first story."
      onBrowse={onBrowse}
      onOpenTitle={onOpenTitle}
      onPlay={onPlay}
      onSave={onSave}
      favorites={favorites}
      watchlist={watchlist}
    />
    <ProfileCollectionRow
      title="Favourites"
      description="The stories this profile loves most."
      collection="favorites"
      titles={favorites}
      emptyMessage="Favourite a film or series and it will appear here."
      onBrowse={onBrowse}
      onOpenTitle={onOpenTitle}
      onPlay={onPlay}
      onSave={onSave}
      favorites={favorites}
      watchlist={watchlist}
    />
  </section>;
}

function ProfileCollectionRow({
  title,
  description,
  collection,
  titles,
  emptyMessage,
  onBrowse,
  onOpenTitle,
  onPlay,
  onSave,
  favorites,
  watchlist,
}: {
  title: string;
  description: string;
  collection: Collection;
  titles: SavedTitle[];
  emptyMessage: string;
  onBrowse: () => void;
  onOpenTitle: (title: Title) => void;
  onPlay: (title: Title) => void;
  onSave: (id: string, collection: Collection) => void;
  favorites: SavedTitle[];
  watchlist: SavedTitle[];
}) {
  return <section className="profile-collection-section" aria-label={title}>
    <div className="profile-collection-heading">
      <div><p className="eyebrow">{collection === "watchlist" ? "SAVE FOR LATER" : "LOVED STORIES"}</p><h2>{title}<span>{titles.length}</span></h2><p>{description}</p></div>
      {titles.length > 0 && <span className="profile-collection-hint">Scroll to explore <Icon name="arrow" size={14} /></span>}
    </div>
    {titles.length > 0 ? <TitleGrid layout="row" titles={titles} onOpen={onOpenTitle} onPlay={onPlay} onSave={onSave} favorites={favorites} watchlist={watchlist} /> : (
      <div className="profile-collection-empty"><span className="profile-info-icon"><Icon name={collection === "watchlist" ? "bookmark" : "heart"} size={19} /></span><p>{emptyMessage}</p><button className="button button-outline" onClick={onBrowse}>Explore catalog <Icon name="arrow" size={15} /></button></div>
    )}
  </section>;
}

function formatDate(value: string) {
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? "—" : date.toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" });
}

function GenreHomeFeed({
  genres,
  genresLoading,
  genresError,
  onRetryGenres,
  recentTitles,
  recentLoading,
  recentError,
  onRetryRecent,
  onShowAllRecent,
  onShowAll,
  onOpenTitle,
  onPlay,
  onSave,
  favorites,
  watchlist,
}: {
  genres: Genre[];
  genresLoading: boolean;
  genresError: string;
  onRetryGenres: () => void;
  recentTitles: Title[];
  recentLoading: boolean;
  recentError: string;
  onRetryRecent: () => void;
  onShowAllRecent: () => void;
  onShowAll: (genre: Genre) => void;
  onOpenTitle: (title: Title) => void;
  onPlay: (title: Title) => void;
  onSave: (id: string, collection: Collection) => void;
  favorites: SavedTitle[];
  watchlist: SavedTitle[];
}) {
  return <section className="home-feed">
    <div className="home-feed-intro">
      <p className="eyebrow">EXPLORE BY GENRE</p>
      <h2>Find your next favorite</h2>
      <p>Pick a mood and browse stories from across the Cinama collection.</p>
    </div>
    <RecentTitlesShelf
      titles={recentTitles}
      loading={recentLoading}
      error={recentError}
      onRetry={onRetryRecent}
      onShowAll={onShowAllRecent}
      onOpenTitle={onOpenTitle}
      onPlay={onPlay}
      onSave={onSave}
      favorites={favorites}
      watchlist={watchlist}
    />
    {!genresLoading && !genresError && genres.length > 0 && <div className="genre-row home-genre-row" aria-label="Jump to a genre">
      {genres.map((genre) => <button key={genre.id} className="genre-chip" onClick={() => document.getElementById(`genre-shelf-${genre.id}`)?.scrollIntoView({ behavior: "smooth", block: "start" })}>{genre.name}</button>)}
    </div>}
    {genresLoading ? (
      <div className="home-feed-message"><span className="spinner" /> Loading genres…</div>
    ) : genresError ? (
      <div className="home-feed-message home-feed-error"><p>{genresError}</p><button className="button button-outline" onClick={onRetryGenres}>Try again</button></div>
    ) : genres.length === 0 ? (
      <div className="home-feed-message">No genres are available yet.</div>
    ) : (
      <div className="genre-shelves">
        {genres.map((genre) => <GenreShelf
          key={genre.id}
          genre={genre}
          onShowAll={onShowAll}
          onOpenTitle={onOpenTitle}
          onPlay={onPlay}
          onSave={onSave}
          favorites={favorites}
          watchlist={watchlist}
        />)}
      </div>
    )}
  </section>;
}

function RecentTitlesShelf({ titles, loading, error, onRetry, onShowAll, onOpenTitle, onPlay, onSave, favorites, watchlist }: {
  titles: Title[];
  loading: boolean;
  error: string;
  onRetry: () => void;
  onShowAll: () => void;
  onOpenTitle: (title: Title) => void;
  onPlay: (title: Title) => void;
  onSave: (id: string, collection: Collection) => void;
  favorites: SavedTitle[];
  watchlist: SavedTitle[];
}) {
  if (!loading && !error && titles.length === 0) return null;

  return <section className="genre-shelf recent-shelf" aria-labelledby="recently-added-heading">
    <div className="genre-shelf-heading">
      <div><p className="eyebrow">FRESH IN THE CATALOG</p><h3 id="recently-added-heading">Recently added</h3></div>
      {!loading && !error && titles.length > 0 && <button className="genre-shelf-link" onClick={onShowAll}>See all recent titles <Icon name="arrow" size={16} /></button>}
    </div>
    {loading && <div className="title-grid title-grid-row shelf-skeletons">{Array.from({ length: 5 }, (_, index) => <div className="skeleton-card" key={index}><div className="skeleton-poster" /><div className="skeleton-line" /><div className="skeleton-line short" /></div>)}</div>}
    {!loading && error && <div className="genre-shelf-message"><p>{error}</p><button className="button button-outline" onClick={onRetry}>Retry</button></div>}
    {!loading && !error && <TitleGrid layout="row" titles={titles} onOpen={onOpenTitle} onPlay={onPlay} onSave={onSave} favorites={favorites} watchlist={watchlist} />}
  </section>;
}

function GenreShelf({
  genre,
  onShowAll,
  onOpenTitle,
  onPlay,
  onSave,
  favorites,
  watchlist,
}: {
  genre: Genre;
  onShowAll: (genre: Genre) => void;
  onOpenTitle: (title: Title) => void;
  onPlay: (title: Title) => void;
  onSave: (id: string, collection: Collection) => void;
  favorites: SavedTitle[];
  watchlist: SavedTitle[];
}) {
  const shelfRef = useRef<HTMLElement | null>(null);
  const [shouldLoad, setShouldLoad] = useState(false);
  const [retryKey, setRetryKey] = useState(0);
  const [titles, setTitles] = useState<Title[]>([]);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    const shelf = shelfRef.current;
    if (!shelf) return;
    if (!("IntersectionObserver" in window)) {
      setShouldLoad(true);
      return;
    }
    const observer = new IntersectionObserver((entries) => {
      if (entries.some((entry) => entry.isIntersecting)) {
        setShouldLoad(true);
        observer.disconnect();
      }
    }, { rootMargin: "420px 0px" });
    observer.observe(shelf);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    if (!shouldLoad) return;
    let active = true;
    setLoading(true);
    setError("");
    api.listTitles({ genre: genre.slug, page: 1, pageSize: 9 })
      .then((result) => {
        if (!active) return;
        setTitles(result.titles);
        setHasMore(result.pagination.total_count > result.titles.length);
        setLoaded(true);
      })
      .catch((loadError: unknown) => {
        if (active) setError(errorMessage(loadError));
      })
      .finally(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [genre.slug, retryKey, shouldLoad]);

  if (loaded && !loading && !error && titles.length === 0) return null;

  return <section className="genre-shelf" id={`genre-shelf-${genre.id}`} ref={shelfRef} aria-labelledby={`genre-${genre.id}`}>
    <div className="genre-shelf-heading">
      <div><p className="eyebrow">CINAMA COLLECTION</p><h3 id={`genre-${genre.id}`}>{genre.name}</h3></div>
      {hasMore && <button className="genre-shelf-link" onClick={() => onShowAll(genre)}>See all <Icon name="arrow" size={16} /></button>}
    </div>
    {loading ? <div className="title-grid title-grid-row shelf-skeletons">{Array.from({ length: 5 }, (_, index) => <div className="skeleton-card" key={index}><div className="skeleton-poster" /><div className="skeleton-line" /><div className="skeleton-line short" /></div>)}</div> : null}
    {!loading && error ? <div className="genre-shelf-message"><p>{error}</p><button className="button button-outline" onClick={() => setRetryKey((current) => current + 1)}>Retry</button></div> : null}
    {!loading && !error && titles.length > 0 && <TitleGrid layout="row" titles={titles} onOpen={onOpenTitle} onPlay={onPlay} onSave={onSave} favorites={favorites} watchlist={watchlist} />}
    {!shouldLoad && !loading && !loaded && <div className="genre-shelf-deferred"><span className="spinner" /> This shelf loads as you browse</div>}
  </section>;
}

function TitleGrid({
  titles,
  layout = "grid",
  onOpen,
  onPlay,
  onSave,
  favorites,
  watchlist,
}: {
  titles: Array<Title | SavedTitle>;
  layout?: "grid" | "row";
  onOpen: (title: Title) => void;
  onPlay: (title: Title) => void;
  onSave: (id: string, collection: Collection) => void;
  favorites: SavedTitle[];
  watchlist: SavedTitle[];
}) {
  return <div className={layout === "row" ? "title-grid title-grid-row" : "title-grid"}>{titles.map((item, index) => {
    const title = item as Title;
    const isFavorite = favorites.some((saved) => saved.id === title.id);
    const isWatchlisted = watchlist.some((saved) => saved.id === title.id);
    return <article className="title-card" key={title.id} style={{ animationDelay: `${Math.min(index % 8, 7) * 35}ms` }}>
      <button className="poster-button" onClick={() => onOpen(title)} aria-label={`View ${title.title}`}>
        <div className="poster-art">{title.poster_url ? <img src={title.poster_url} alt={`${title.title} poster`} loading="lazy" onError={(event) => { event.currentTarget.style.display = "none"; }} /> : <PosterFallback title={title.title} type={title.type} />}</div>
        <span className="poster-scrim" />
        <span className="card-type">{title.type === "movie" ? "FILM" : "SERIES"}</span>
        <span className="card-open"><Icon name="arrow" size={17} /></span>
      </button>
      <div className="card-copy">
        <button className="card-title" onClick={() => onOpen(title)}>{title.title}</button>
        <div className="card-meta"><span>{releaseYear("release_date" in title ? title.release_date : undefined) || (title.type === "movie" ? "Feature film" : "Series")}</span>{"maturity_rating" in title && title.maturity_rating && <><i /> <span>{title.maturity_rating}</span></>}</div>
        <div className="card-actions">
          <button className="card-action-play" onClick={() => onPlay(title)} disabled={title.type !== "movie"} aria-label={`Play ${title.title}`} title={title.type === "series" ? "Choose an episode from details" : "Play"}><Icon name="play" size={13} fill /></button>
          <button className={isFavorite ? "card-action saved" : "card-action"} onClick={() => onSave(title.id, "favorites")} aria-label={isFavorite ? "Remove from favourites" : "Add to favourites"} title={isFavorite ? "Remove favourite" : "Add favourite"}><Icon name="heart" size={15} fill={isFavorite} /></button>
          <button className={isWatchlisted ? "card-action saved" : "card-action"} onClick={() => onSave(title.id, "watchlist")} aria-label={isWatchlisted ? "Remove from watchlist" : "Add to watchlist"} title={isWatchlisted ? "Remove from watchlist" : "Add to watchlist"}><Icon name="bookmark" size={15} fill={isWatchlisted} /></button>
        </div>
      </div>
    </article>;
  })}</div>;
}

function PosterFallback({ title, type }: { title: string; type: string }) {
  return <div className="poster-fallback"><span className="poster-fallback-orbit" /><span className="poster-fallback-kicker">CINAMA ORIGINALS</span><strong>{title}</strong><span className="poster-fallback-type">{type === "movie" ? "A FEATURE FILM" : "A SERIES"}</span></div>;
}

function TitleSkeletons() {
  return <div className="title-grid">{Array.from({ length: 8 }, (_, index) => <div className="skeleton-card" key={index}><div className="skeleton-poster" /><div className="skeleton-line" /><div className="skeleton-line short" /></div>)}</div>;
}

function TitleDetails({
  title,
  token,
  profile,
  loading,
  seasons,
  episodesBySeason,
  expandedSeason,
  onExpandSeason,
  onClose,
  onOpenTitle,
  onOpenPerson,
  onPlay,
  onPlayEpisode,
  onSave,
  onSignInToReview,
  onChooseProfile,
  favorites,
  watchlist,
}: {
  title: Title;
  token: string | null;
  profile: Profile | null;
  loading: boolean;
  seasons: Season[];
  episodesBySeason: Record<string, Episode[]>;
  expandedSeason: string | null;
  onExpandSeason: (season: Season) => void;
  onClose: () => void;
  onOpenTitle: (title: Title) => void;
  onOpenPerson: (personID: string) => void;
  onPlay: (title: Title) => void;
  onPlayEpisode: (episode: Episode) => void;
  onSave: (titleID: string, collection: Collection) => void;
  onSignInToReview: () => void;
  onChooseProfile: () => void;
  favorites: SavedTitle[];
  watchlist: SavedTitle[];
}) {
  const [activeTab, setActiveTab] = useState<"details" | "reviews">("details");
  const isFavorite = favorites.some((item) => item.id === title.id);
  const isWatchlisted = watchlist.some((item) => item.id === title.id);
  const backdropURL = title.backdrop_url || title.poster_url;
  useEffect(() => setActiveTab("details"), [title.id]);
  return <article className="detail-page" aria-label={`${title.title} details`}>
    <section className="detail-hero" style={backdropURL ? { backgroundImage: `linear-gradient(90deg, rgba(7,15,43,.93) 0%, rgba(7,15,43,.74) 50%, rgba(7,15,43,.42) 100%), linear-gradient(0deg, #10152f 0%, rgba(16,21,47,.08) 72%), url("${safeCssURL(backdropURL)}")` } : undefined}>
      <button className="button button-glass detail-back" onClick={onClose}><Icon name="chevron" size={15} /><span>Back to browse</span></button>
      <div className="detail-hero-layout">
        <div className="detail-poster">
          <PosterFallback title={title.title} type={title.type} />
          {title.poster_url && <img src={title.poster_url} alt={`${title.title} poster`} onError={(event) => event.currentTarget.remove()} />}
        </div>
        <div className="detail-copy">
          <p className="hero-kicker"><span className="kicker-line" /> CINAMA COLLECTION</p>
          <h1>{title.title}</h1>
          <div className="detail-meta">
            <span className="content-tag">{title.type === "movie" ? "FILM" : "SERIES"}</span>
            {releaseYear(title.release_date) && <span>{releaseYear(title.release_date)}</span>}
            {title.runtime_minutes && <span>{title.runtime_minutes} min</span>}
            {title.maturity_rating && <span className="rating-tag">{title.maturity_rating}</span>}
          </div>
          <p className="detail-description">{title.description || "No description has been added yet."}</p>
          <div className="detail-buttons">
            {title.type === "movie" && <button className="button button-primary" onClick={() => onPlay(title)}><Icon name="play" size={16} fill /> Play film</button>}
            <button className={isFavorite ? "button button-glass is-saved" : "button button-glass"} onClick={() => onSave(title.id, "favorites")}><Icon name="heart" size={16} fill={isFavorite} /> {isFavorite ? "In favourites" : "Favourite"}</button>
            <button className={isWatchlisted ? "button button-glass is-saved" : "button button-glass"} onClick={() => onSave(title.id, "watchlist")}><Icon name="bookmark" size={16} fill={isWatchlisted} /> {isWatchlisted ? "In watchlist" : "Watchlist"}</button>
          </div>
          {title.genres && title.genres.length > 0 && <div className="detail-genres">{title.genres.map((genre) => <span className="detail-genre" key={genre.id}>{genre.name}</span>)}</div>}
        </div>
      </div>
    </section>
    <div className="detail-body">
      <div className="detail-tabs" role="tablist" aria-label={`${title.title} information`}>
        <button className={activeTab === "details" ? "detail-tab active" : "detail-tab"} role="tab" aria-selected={activeTab === "details"} onClick={() => setActiveTab("details")}>Details</button>
        <button className={activeTab === "reviews" ? "detail-tab active" : "detail-tab"} role="tab" aria-selected={activeTab === "reviews"} onClick={() => setActiveTab("reviews")}>Reviews</button>
      </div>
      {activeTab === "details" ? <section className="detail-tab-panel" role="tabpanel" aria-label="Details">
        {title.cast && title.cast.length > 0 && <div className="cast-section"><p className="eyebrow">CAST &amp; CREW</p><div className="cast-list">{title.cast.slice(0, 8).map((member) => <button className="cast-person" key={`${member.person_id}-${member.role}`} onClick={() => onOpenPerson(member.person_id)} aria-label={`View ${member.name} profile`}><span className="cast-avatar">{member.name.slice(0, 1).toUpperCase()}</span><span><strong>{member.name}</strong><small>{member.character_name || member.role}</small></span></button>)}</div></div>}
        {title.type === "series" && <div className="episodes-section"><div className="episodes-heading"><div><p className="eyebrow">THE EPISODES</p><h3>Choose where to begin</h3></div><span className="season-count">{seasons.length} {seasons.length === 1 ? "season" : "seasons"}</span></div>
          {loading && <div className="episode-loading"><span className="spinner" /> Loading episodes…</div>}
          {!loading && seasons.length === 0 && <p className="muted-copy">No episodes have been added to this series yet.</p>}
          {seasons.map((season) => <div className="season-block" key={season.id}>
            <button className="season-toggle" onClick={() => onExpandSeason(season)}><span><strong>{season.name || `Season ${season.season_number}`}</strong><small>{season.release_date?.slice(0, 4) || `Season ${season.season_number}`}</small></span><Icon name={expandedSeason === season.id ? "chevron-up" : "chevron-down"} size={17} /></button>
            {expandedSeason === season.id && <div className="episode-list">{episodesBySeason[season.id] ? episodesBySeason[season.id].map((episode) => <article className="episode-row" key={episode.id}><span className="episode-number">{String(episode.episode_number).padStart(2, "0")}</span><div className="episode-copy"><strong>{episode.title}</strong><p>{episode.description || "An episode from this series."}</p><small>{episode.runtime_minutes ? `${episode.runtime_minutes} min` : "Episode"}</small></div><button className="episode-play" onClick={() => onPlayEpisode(episode)} aria-label={`Play ${episode.title}`}><Icon name="play" size={15} fill /></button></article>) : <div className="episode-loading"><span className="spinner" /> Loading…</div>}</div>}
          </div>)}
        </div>}
        {!title.cast?.length && title.type !== "series" && <p className="muted-copy detail-empty-copy">More details will be added soon.</p>}
        <RelatedTitles title={title} onOpen={onOpenTitle} />
      </section> : <section className="detail-tab-panel" role="tabpanel" aria-label="Reviews">
        <ReviewsPanel titleID={title.id} token={token} profile={profile} onSignIn={onSignInToReview} onChooseProfile={onChooseProfile} />
      </section>}
    </div>
  </article>;
}

function PersonDetails({ person, onBack, onOpenTitle }: {
  person: Person;
  onBack: () => void;
  onOpenTitle: (title: Title) => void;
}) {
  return <article className="person-page" aria-label={`${person.name} filmography`}>
    <button className="button button-glass person-back" onClick={onBack}><Icon name="chevron" size={15} /><span>Back to title</span></button>
    <header className="person-profile-hero">
      <div className="person-portrait"><span>{person.name.slice(0, 1).toUpperCase()}</span>{person.profile_image_url && <img src={person.profile_image_url} alt={`${person.name}`} onError={(event) => event.currentTarget.remove()} />}</div>
      <div className="person-profile-copy"><p className="eyebrow">CAST &amp; CREW</p><h1>{person.name}</h1><p>{person.biography || "No biography has been added yet."}</p><span className="person-credit-count">{person.credits?.length ?? 0} catalog {person.credits?.length === 1 ? "credit" : "credits"}</span></div>
    </header>
    <section className="person-filmography" aria-labelledby="person-filmography-title">
      <div className="person-filmography-heading"><div><p className="eyebrow">ON CINAMA</p><h2 id="person-filmography-title">Movies &amp; series</h2></div></div>
      {person.credits && person.credits.length > 0 ? <div className="person-credit-grid">{person.credits.map((credit, index) => <button className="person-credit-card" key={`${credit.title.id}-${credit.role}-${index}`} onClick={() => onOpenTitle(credit.title)}>
        <span className="person-credit-poster">{credit.title.poster_url ? <img src={credit.title.poster_url} alt={`${credit.title.title} poster`} onError={(event) => event.currentTarget.remove()} /> : <span>{credit.title.title.slice(0, 1)}</span>}</span>
        <span className="person-credit-copy"><strong>{credit.title.title}</strong><small>{credit.title.type === "movie" ? "Movie" : "Series"}{releaseYear(credit.title.release_date) ? ` · ${releaseYear(credit.title.release_date)}` : ""}</small><small className="person-credit-role">{credit.role}{credit.character_name ? ` · ${credit.character_name}` : ""}</small></span>
      </button>)}</div> : <div className="person-no-credits"><Icon name="info" size={22} /><p>No movies or series are linked to this person yet.</p></div>}
    </section>
  </article>;
}

function ReviewsPanel({ titleID, token, profile, onSignIn, onChooseProfile }: {
  titleID: string;
  token: string | null;
  profile: Profile | null;
  onSignIn: () => void;
  onChooseProfile: () => void;
}) {
  const [reviews, setReviews] = useState<Review[]>([]);
  const [averageRating, setAverageRating] = useState(0);
  const [reviewCount, setReviewCount] = useState(0);
  const [totalPages, setTotalPages] = useState(1);
  const [page, setPage] = useState(1);
  const [reloadKey, setReloadKey] = useState(0);
  const [ownReview, setOwnReview] = useState<Review | null>(null);
  const [ownLoading, setOwnLoading] = useState(false);
  const [loading, setLoading] = useState(true);
  const [submitting, setSubmitting] = useState(false);
  const [sort, setSort] = useState<"newest" | "highest" | "lowest">("newest");
  const [composerOpen, setComposerOpen] = useState(false);
  const [rating, setRating] = useState(5);
  const [body, setBody] = useState("");
  const [error, setError] = useState("");
  const [listError, setListError] = useState("");

  useEffect(() => {
    let active = true;
    setLoading(true);
    setListError("");
    api.listReviews(titleID, page, sort)
      .then((result) => {
        if (!active) return;
        setError("");
        setReviews((current) => page === 1 ? result.reviews : [...current, ...result.reviews]);
        setAverageRating(result.average_rating);
        setReviewCount(result.review_count);
        setTotalPages(result.pagination.total_pages);
      })
      .catch((requestError: unknown) => {
        if (active) setListError(errorMessage(requestError));
      })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [titleID, page, reloadKey, sort]);

  useEffect(() => {
    let active = true;
    if (!token || !profile) {
      setOwnReview(null);
      setOwnLoading(false);
      setComposerOpen(false);
      return () => { active = false; };
    }
    setOwnReview(null);
    setComposerOpen(false);
    setOwnLoading(true);
    api.getOwnReview(token, profile.id, titleID)
      .then((review) => {
        if (!active) return;
        setError("");
        setOwnReview(review);
      })
      .catch((requestError: unknown) => {
        if (!active) return;
        if (requestError instanceof ApiError && requestError.status === 404) setOwnReview(null);
        else setError(errorMessage(requestError));
      })
      .finally(() => { if (active) setOwnLoading(false); });
    return () => { active = false; };
  }, [token, profile?.id, titleID]);

  function openComposer() {
    setRating(ownReview?.rating ?? 5);
    setBody(ownReview?.body ?? "");
    setError("");
    setComposerOpen(true);
  }

  async function submitReview(event: FormEvent) {
    event.preventDefault();
    if (!token || !profile) return;
    setSubmitting(true);
    setError("");
    try {
      const saved = ownReview
        ? await api.updateReview(token, profile.id, titleID, rating, body)
        : await api.createReview(token, profile.id, titleID, rating, body);
      setOwnReview(saved);
      setComposerOpen(false);
      setReviews([]);
      setPage(1);
      setReloadKey((current) => current + 1);
    } catch (requestError) {
      setError(errorMessage(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  async function deleteOwnReview() {
    if (!token || !profile) return;
    setSubmitting(true);
    setError("");
    try {
      await api.deleteReview(token, profile.id, titleID);
      setOwnReview(null);
      setComposerOpen(false);
      setReviews([]);
      setPage(1);
      setReloadKey((current) => current + 1);
    } catch (requestError) {
      setError(errorMessage(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  function changeSort(nextSort: "newest" | "highest" | "lowest") {
    setReviews([]);
    setPage(1);
    setSort(nextSort);
  }

  return <div className="reviews-panel">
    <div className="reviews-heading">
      <div><p className="eyebrow">COMMUNITY REVIEWS</p><h2>What viewers think</h2></div>
      <div className="reviews-toolbar">
        <label className="review-sort-control">Sort by<select value={sort} onChange={(event) => changeSort(event.target.value as "newest" | "highest" | "lowest")}>
          <option value="newest">Newest</option><option value="highest">Highest rated</option><option value="lowest">Lowest rated</option>
        </select></label>
        <div className="review-summary" aria-label={reviewCount ? `${averageRating.toFixed(1)} out of 5 from ${reviewCount} reviews` : "No reviews yet"}>
          <span className="review-summary-star">★</span><strong>{reviewCount ? averageRating.toFixed(1) : "—"}</strong><small>{reviewCount} {reviewCount === 1 ? "review" : "reviews"}</small>
        </div>
      </div>
    </div>

    {token ? profile ? <div className="review-own-actions">
      <span>{ownLoading ? "Checking your review…" : ownReview ? `Reviewing as ${profile.name}` : `Share your thoughts as ${profile.name}`}</span>
      {!ownLoading && <div className="review-own-buttons">
        <button className="button button-glass" onClick={openComposer}>{ownReview ? "Edit your review" : "Write a review"}</button>
        {ownReview && <button className="review-delete" onClick={() => void deleteOwnReview()} disabled={submitting}>Delete</button>}
      </div>}
    </div> : <div className="review-auth-callout"><span>Choose a profile to write a review.</span><button className="button button-glass" onClick={onChooseProfile}>Choose profile</button></div>
      : <div className="review-auth-callout"><span>Sign in to share your review.</span><button className="button button-glass" onClick={onSignIn}>Sign in</button></div>}

    {composerOpen && <form className="review-composer" onSubmit={(event) => void submitReview(event)}>
      <div className="review-composer-heading"><strong>{ownReview ? "Edit your review" : "Write a review"}<small>One review per profile for each title.</small></strong><button type="button" className="icon-button" onClick={() => setComposerOpen(false)} aria-label="Close review form"><Icon name="close" size={17} /></button></div>
      <div className="rating-picker" role="radiogroup" aria-label="Your rating">
        {Array.from({ length: 5 }, (_, index) => {
          const value = index + 1;
          return <button key={value} type="button" role="radio" aria-checked={rating === value} aria-label={`${value} out of 5 stars`} className={value <= rating ? "rating-star selected" : "rating-star"} onClick={() => setRating(value)}>★</button>;
        })}
      </div>
      <label className="review-body-label">Your thoughts<textarea maxLength={2000} value={body} onChange={(event) => setBody(event.target.value)} placeholder="What stayed with you after watching?" rows={4} /></label>
      <div className="review-composer-footer"><small>{body.length}/2000</small><button className="button button-primary" disabled={submitting}>{submitting ? "Saving…" : ownReview ? "Save changes" : "Post review"}</button></div>
    </form>}

    {error && <p className="review-error" role="alert">{error}</p>}
    {listError && <div className="reviews-error" role="alert"><span>{listError}</span><button className="button button-outline" onClick={() => setReloadKey((current) => current + 1)}>Try again</button></div>}
    {loading && reviews.length === 0 ? <div className="review-loading"><span className="spinner" /> Loading reviews…</div> : !listError && reviews.length === 0 ? <div className="reviews-empty"><span className="reviews-empty-icon">✦</span><strong>Be the first to share a thought.</strong><p>Ratings and reviews help everyone find their next favourite story.</p></div> : reviews.length > 0 ? <div className="review-list">
      {reviews.map((review) => <article className="review-card" key={review.id}>
        <div className="review-avatar">{review.profile_name.slice(0, 1).toUpperCase()}</div>
        <div className="review-content"><div className="review-card-heading"><strong>{review.profile_name}</strong><time dateTime={review.created_at}>{new Date(review.created_at).toLocaleDateString(undefined, { year: "numeric", month: "short", day: "numeric" })}</time></div><div className="review-stars" aria-label={`${review.rating} out of 5 stars`}>{"★".repeat(review.rating)}<span>{"★".repeat(5 - review.rating)}</span></div><p>{review.body || <em>Rated without a written review.</em>}</p></div>
      </article>)}
      {page < totalPages && <button className="button button-glass review-load-more" disabled={loading} onClick={() => setPage((current) => current + 1)}>{loading ? "Loading…" : "Load more reviews"}</button>}
    </div> : null}
  </div>;
}

function RelatedTitles({ title, onOpen }: { title: Title; onOpen: (title: Title) => void }) {
  const [related, setRelated] = useState<Title[]>([]);
  const [loading, setLoading] = useState(false);
  const genreKey = title.genres?.map((genre) => genre.slug).join(",") ?? "";

  useEffect(() => {
    let active = true;
    const firstGenre = title.genres?.[0];
    if (!firstGenre) {
      setRelated([]);
      return () => { active = false; };
    }
    setRelated([]);
    setLoading(true);
    api.listTitles({ genre: firstGenre.slug, page: 1 })
      .then((result) => {
        if (!active) return;
        const genreSlugs = new Set(title.genres?.map((genre) => genre.slug) ?? []);
        const candidates = result.titles
          .filter((candidate) => candidate.id !== title.id)
          .map((candidate) => ({
            title: candidate,
            sharedGenres: candidate.genres?.filter((genre) => genreSlugs.has(genre.slug)).length ?? 0,
          }))
          .sort((left, right) => right.sharedGenres - left.sharedGenres);
        setRelated(candidates.slice(0, 6).map((candidate) => candidate.title));
      })
      .catch(() => { if (active) setRelated([]); })
      .finally(() => { if (active) setLoading(false); });
    return () => { active = false; };
  }, [title.id, genreKey]);

  if (!title.genres?.length) return null;
  return <section className="related-section" aria-label="More like this">
    <div className="related-heading"><div><p className="eyebrow">SHARED GENRES</p><h3>More like this</h3></div></div>
    {loading && related.length === 0 ? <p className="muted-copy">Finding stories you might like…</p> : related.length === 0 ? <p className="muted-copy">More picks from this genre are on the way.</p> : <div className="related-title-grid">
      {related.map((item) => <button className="related-title-card" key={item.id} onClick={() => onOpen(item)} aria-label={`View ${item.title}`}>
        <span className="related-poster">
          <PosterFallback title={item.title} type={item.type} />
          {item.poster_url && <img src={item.poster_url} alt="" loading="lazy" onError={(event) => event.currentTarget.remove()} />}
        </span>
        <span className="related-title-copy"><strong>{item.title}</strong><small>{releaseYear(item.release_date) || (item.type === "movie" ? "Film" : "Series")}</small></span>
      </button>)}
    </div>}
  </section>;
}

function AuthDialog({ onClose, onAuthenticated }: { onClose: () => void; onAuthenticated: (login: { access_token: string; user: User }) => void | Promise<void> }) {
  const [registering, setRegistering] = useState(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function submit(event: FormEvent) {
    event.preventDefault();
    setError("");
    setSubmitting(true);
    try {
      if (registering) await api.register(email, password);
      const result = await api.login(email, password);
      await onAuthenticated(result);
    } catch (requestError) {
      setError(errorMessage(requestError));
    } finally {
      setSubmitting(false);
    }
  }

  return <div className="overlay centered-overlay" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="auth-dialog dialog-card" role="dialog" aria-modal="true" aria-labelledby="auth-title">
      <button className="dialog-close" onClick={onClose} aria-label="Close"><Icon name="close" size={18} /></button>
      <div className="dialog-emblem"><Icon name="spark" size={22} /></div>
      <p className="eyebrow">WELCOME TO CINAMA</p>
      <h2 id="auth-title">{registering ? "Make it your movie night." : "Your next story is waiting."}</h2>
      <p className="dialog-intro">{registering ? "Create an account to build your own little corner of cinema." : "Sign in to save your lists and start watching."}</p>
      <form className="auth-form" onSubmit={(event) => void submit(event)}>
        <label>Email address<input type="email" autoComplete="email" required value={email} onChange={(event) => setEmail(event.target.value)} placeholder="you@example.com" /></label>
        <label>Password<input type="password" autoComplete={registering ? "new-password" : "current-password"} required minLength={registering ? 12 : undefined} value={password} onChange={(event) => setPassword(event.target.value)} placeholder={registering ? "At least 12 characters" : "Your password"} /></label>
        {registering && <p className="field-hint">Use 12–128 characters for your password.</p>}
        {error && <p className="form-error" role="alert">{error}</p>}
        <button className="button button-primary auth-submit" disabled={submitting}>{submitting ? <><span className="spinner spinner-dark" /> One moment…</> : registering ? "Create account" : "Sign in"}<Icon name="arrow" size={16} /></button>
      </form>
      <p className="auth-switch">{registering ? "Already have an account?" : "New around here?"} <button onClick={() => { setRegistering(!registering); setError(""); }}>{registering ? "Sign in" : "Create an account"}</button></p>
      <div className="secure-note"><Icon name="lock" size={13} /> Your account stays yours. We never store your password in this browser.</div>
    </section>
  </div>;
}

function SubscribeDialog({ busy, onClose, onActivate }: { busy: boolean; onClose: () => void; onActivate: () => void }) {
  return <div className="overlay centered-overlay" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="subscribe-dialog dialog-card" role="dialog" aria-modal="true" aria-labelledby="subscribe-title">
      <button className="dialog-close" onClick={onClose} aria-label="Close"><Icon name="close" size={18} /></button>
      <div className="free-plan-art"><div className="free-plan-orbit orbit-one" /><div className="free-plan-orbit orbit-two" /><span className="free-plan-star">✦</span><span className="free-plan-label">CINAMA<br />DEMO PASS</span></div>
      <p className="eyebrow">ONE SMALL STEP TO PLAY</p>
      <h2 id="subscribe-title">Your free pass is on us.</h2>
      <p className="dialog-intro">Activate the demo plan to watch the open-license sample streams in this project. No payment details, no catch.</p>
      <div className="plan-perks"><span><Icon name="check" size={15} /> Free for 30 days</span><span><Icon name="check" size={15} /> Just for this demo</span><span><Icon name="check" size={15} /> Cancel anytime</span></div>
      <button className="button button-primary auth-submit" disabled={busy} onClick={onActivate}>{busy ? <><span className="spinner spinner-dark" /> Activating…</> : "Activate free pass"}<Icon name="arrow" size={16} /></button>
      <p className="plan-footnote">This is a test project. The demo plan is simulated and has no billing.</p>
    </section>
  </div>;
}

function ProfileDialog({ profiles, busy, onClose, onSelect, onCreate }: { profiles: Profile[]; busy: boolean; onClose: () => void; onSelect: (profile: Profile) => void; onCreate: (name: string) => void }) {
  const [creating, setCreating] = useState(profiles.length === 0);
  const [name, setName] = useState("");
  return <div className="overlay centered-overlay" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="profile-dialog dialog-card" role="dialog" aria-modal="true" aria-labelledby="profile-title">
      <button className="dialog-close" onClick={onClose} aria-label="Close"><Icon name="close" size={18} /></button>
      <div className="dialog-emblem"><Icon name="users" size={22} /></div>
      <p className="eyebrow">WHO’S WATCHING?</p><h2 id="profile-title">Choose a profile</h2><p className="dialog-intro">Your lists and movie picks stay separate for each person.</p>
      {profiles.length > 0 && <div className="profile-options">{profiles.map((profile, index) => <button key={profile.id} className="profile-option" onClick={() => onSelect(profile)} disabled={busy}><span className={`profile-avatar avatar-${index % 4}`}>{profile.name.slice(0, 1).toUpperCase()}</span><span><strong>{profile.name}</strong><small>Ready for a good story</small></span><Icon name="arrow" size={17} /></button>)}</div>}
      {!creating && <button className="create-profile-link" onClick={() => setCreating(true)}><Icon name="plus" size={17} /> Add another profile</button>}
      {creating && <form className="create-profile-form" onSubmit={(event) => { event.preventDefault(); if (name.trim()) onCreate(name.trim()); }}><label>New profile name<input autoFocus maxLength={40} value={name} onChange={(event) => setName(event.target.value)} placeholder="e.g. Alex" /></label><button className="button button-primary" disabled={busy || !name.trim()}>{busy ? "Creating…" : "Create profile"}</button></form>}
    </section>
  </div>;
}

function PlayerDialog({ session, title, onClose }: { session: PlaybackSession; title: string; onClose: () => void }) {
  const videoRef = useRef<HTMLVideoElement>(null);
  const stageRef = useRef<HTMLDivElement>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [buffering, setBuffering] = useState(false);
  const [retryCount, setRetryCount] = useState(0);
  const [isFullscreen, setIsFullscreen] = useState(false);

  useEffect(() => {
    let active = true;
    let destroyPlayer: (() => void) | undefined;
    const video = videoRef.current;
    if (!video) return;
    setError("");
    setLoading(true);
    setBuffering(false);

    const handleLoadStart = () => { setLoading(true); setBuffering(false); };
    const handleWaiting = () => { setLoading(false); setBuffering(true); };
    const handlePlaying = () => { setLoading(false); setBuffering(false); setError(""); };
    const handleCanPlay = () => { setLoading(false); setBuffering(false); };
    const handleMediaError = () => {
      setLoading(false);
      setBuffering(false);
      setError("This sample stream could not be loaded. The source may be unavailable or block browser playback.");
    };
    video.addEventListener("loadstart", handleLoadStart);
    video.addEventListener("waiting", handleWaiting);
    video.addEventListener("playing", handlePlaying);
    video.addEventListener("canplay", handleCanPlay);
    video.addEventListener("error", handleMediaError);

    if (video.canPlayType("application/vnd.apple.mpegurl")) {
      video.src = session.stream_url;
    } else {
      void import("hls.js").then(({ default: Hls }) => {
        if (!active) return;
        if (!Hls.isSupported()) {
          setLoading(false);
          setError("This browser cannot play HLS streams. Try the latest Chrome, Safari, or Firefox.");
          return;
        }
        const hls = new Hls({ enableWorker: true });
        destroyPlayer = () => hls.destroy();
        hls.loadSource(session.stream_url);
        hls.attachMedia(video);
        hls.on(Hls.Events.MANIFEST_PARSED, () => { if (active) setLoading(false); });
        hls.on(Hls.Events.ERROR, (_event, data) => {
          if (data.fatal && active) {
            setLoading(false);
            setBuffering(false);
            setError("This sample stream could not be loaded. The source may be unavailable or block browser playback.");
          }
        });
      }).catch(() => {
        if (active) {
          setLoading(false);
          setError("The HLS player could not be loaded. Check your internet connection and try again.");
        }
      });
    }
    return () => {
      active = false;
      video.removeEventListener("loadstart", handleLoadStart);
      video.removeEventListener("waiting", handleWaiting);
      video.removeEventListener("playing", handlePlaying);
      video.removeEventListener("canplay", handleCanPlay);
      video.removeEventListener("error", handleMediaError);
      destroyPlayer?.();
      video.removeAttribute("src");
      video.load();
    };
  }, [retryCount, session.stream_url]);

  useEffect(() => {
    const updateFullscreen = () => setIsFullscreen(document.fullscreenElement === stageRef.current);
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape" && !document.fullscreenElement) onClose();
    };
    document.addEventListener("fullscreenchange", updateFullscreen);
    document.addEventListener("keydown", handleKeyDown);
    return () => {
      document.removeEventListener("fullscreenchange", updateFullscreen);
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [onClose]);

  async function toggleFullscreen() {
    const stage = stageRef.current;
    if (!stage) return;
    try {
      if (document.fullscreenElement === stage) await document.exitFullscreen();
      else if (stage.requestFullscreen) await stage.requestFullscreen();
      else setError("Full-screen mode is not available in this browser.");
    } catch {
      setError("Full-screen mode could not be started. Check your browser permissions and try again.");
    }
  }

  return <div className="overlay player-overlay" onMouseDown={(event) => { if (event.target === event.currentTarget) onClose(); }}>
    <section className="player-dialog" role="dialog" aria-modal="true" aria-label={`Playing ${title}`}>
      <div className="player-topline"><div><p className="eyebrow">NOW PLAYING</p><h2>{title}</h2></div><button className="dialog-close player-close" onClick={onClose} aria-label="Stop playback"><Icon name="close" size={20} /></button></div>
      <div className="video-stage" ref={stageRef}>
        <video ref={videoRef} controls autoPlay playsInline aria-label={`${title} video`} />
        <div className="video-brand">CINAMA<span>.</span></div>
        {(loading || buffering) && !error && <div className="video-loading" role="status"><span className="spinner" /><span>{buffering ? "Reconnecting to the stream…" : "Loading stream…"}</span></div>}
        {error && <div className="video-error" role="alert"><Icon name="signal" size={24} /><p>{error}</p><div className="video-error-actions"><button className="button button-primary" onClick={() => setRetryCount((current) => current + 1)}>Retry stream</button><button className="button button-outline" onClick={onClose}>Stop playback</button></div></div>}
        <button className="button button-glass player-fullscreen" onClick={() => void toggleFullscreen()} aria-label={isFullscreen ? "Exit full screen" : "Enter full screen"}>{isFullscreen ? "Exit full screen" : "Full screen"}</button>
      </div>
      <div className="player-caption"><span><span className="live-dot" /> Demo stream</span><span>Open HLS sample · Playback session protected by your account</span></div>
    </section>
  </div>;
}

function Icon({ name, size = 18, fill = false }: { name: string; size?: number; fill?: boolean }) {
  const common = { width: size, height: size, viewBox: "0 0 24 24", fill: fill ? "currentColor" : "none", stroke: "currentColor", strokeWidth: 1.8, strokeLinecap: "round" as const, strokeLinejoin: "round" as const, "aria-hidden": true as const };
  const paths: Record<string, ReactNode> = {
    search: <><circle cx="11" cy="11" r="7" /><path d="m20 20-4-4" /></>,
    play: <path d="m9 6 10 6-10 6z" />,
    plus: <><path d="M12 5v14M5 12h14" /></>,
    heart: <path d="M20.8 8.7c0 5.1-8.8 10.1-8.8 10.1S3.2 13.8 3.2 8.7A4.5 4.5 0 0 1 12 6.4a4.5 4.5 0 0 1 8.8 2.3Z" />,
    bookmark: <path d="M6 4.8A1.8 1.8 0 0 1 7.8 3h8.4A1.8 1.8 0 0 1 18 4.8V21l-6-3.8L6 21z" />,
    close: <><path d="m18 6-12 12M6 6l12 12" /></>,
    info: <><circle cx="12" cy="12" r="9" /><path d="M12 11v5M12 8h.01" /></>,
    arrow: <><path d="M5 12h14M13 6l6 6-6 6" /></>,
    chevron: <path d="m9 18 6-6-6-6" />,
    "chevron-down": <path d="m6 9 6 6 6-6" />,
    "chevron-up": <path d="m6 15 6-6 6 6" />,
    episodes: <><rect x="3" y="4" width="18" height="16" rx="2" /><path d="M7 4v16M17 4v16M7 9h10M7 15h10" /></>,
    user: <><circle cx="12" cy="8" r="3.5" /><path d="M5 20a7 7 0 0 1 14 0" /></>,
    users: <><path d="M16 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2" /><circle cx="10" cy="7" r="4" /><path d="M20 21v-2a4 4 0 0 0-3-3.9M16 3.2a4 4 0 0 1 0 7.6" /></>,
    logout: <><path d="M10 17l5-5-5-5M15 12H3" /><path d="M12 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2h-6" /></>,
    check: <path d="m5 12 4 4L19 6" />,
    lock: <><rect x="4" y="10" width="16" height="11" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" /></>,
    spark: <><path d="m12 3 1.9 5.8L20 11l-6.1 2.2L12 19l-1.9-5.8L4 11l6.1-2.2z" /><path d="m19 16 .8 2.2L22 19l-2.2.8L19 22l-.8-2.2L16 19l2.2-.8z" /></>,
    signal: <><path d="M2 8.8a15 15 0 0 1 20 0M5 12a10.5 10.5 0 0 1 14 0m-11 3a5.8 5.8 0 0 1 8 0M12 19h.01" /></>,
    external: <><path d="M14 3h7v7M10 14 21 3" /><path d="M19 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2h6" /></>,
  };
  return <svg {...common}>{paths[name] ?? paths.spark}</svg>;
}