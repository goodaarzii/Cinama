import { useEffect, useMemo, useRef, useState, type FormEvent, type ReactNode } from "react";
import { api, type AdminCastInput, type AdminTitle, type CatalogImage, type Episode, type Genre, type Person, type Season, type SubscriptionPlan } from "./api";

type Props = {
  token: string;
  onBack: () => void;
  onSignOut: () => void;
  onNotify: (message: string) => void;
};
type AdminTab = "titles" | "genres" | "people" | "subscriptions";
type CastDraft = AdminCastInput & { name: string };
type TitleDraft = {
  type: "movie" | "series";
  title: string;
  description: string;
  release_date: string;
  runtime_minutes: string;
  maturity_rating: string;
  video_url: string;
  is_featured: boolean;
};
type EpisodeDraft = {
  episode_number: string;
  title: string;
  description: string;
  release_date: string;
  runtime_minutes: string;
  video_url: string;
};

const emptyTitle: TitleDraft = {
  type: "movie", title: "", description: "", release_date: "", runtime_minutes: "", maturity_rating: "", video_url: "", is_featured: false,
};
const emptyEpisode: EpisodeDraft = {
  episode_number: "1", title: "", description: "", release_date: "", runtime_minutes: "", video_url: "",
};

function messageOf(error: unknown) {
  return error instanceof Error ? error.message : "Something went wrong. Please try again.";
}

function toOptionalNumber(value: string) {
  if (!value.trim()) return null;
  const parsed = Number(value);
  return Number.isFinite(parsed) ? parsed : null;
}

function AdminField({ label, children }: { label: string; children: ReactNode }) {
  return <label className="admin-field"><span>{label}</span>{children}</label>;
}

export default function AdminPanel({ token, onBack, onSignOut, onNotify }: Props) {
  const [tab, setTab] = useState<AdminTab>("titles");
  const [titles, setTitles] = useState<AdminTitle[]>([]);
  const [genres, setGenres] = useState<Genre[]>([]);
  const [people, setPeople] = useState<Person[]>([]);
  const [titleSearch, setTitleSearch] = useState("");
  const [personSearch, setPersonSearch] = useState("");
  const [typeFilter, setTypeFilter] = useState("");
  const [includeArchived, setIncludeArchived] = useState(false);
  const [page, setPage] = useState(1);
  const [totalPages, setTotalPages] = useState(1);
  const [loadingTitles, setLoadingTitles] = useState(true);
  const [selectedTitle, setSelectedTitle] = useState<AdminTitle | null>(null);
  const [creatingTitle, setCreatingTitle] = useState(false);
  const [titleDraft, setTitleDraft] = useState<TitleDraft>(emptyTitle);
  const [castDraft, setCastDraft] = useState<CastDraft[]>([]);
  const [selectedGenres, setSelectedGenres] = useState<string[]>([]);
  const [imageRecords, setImageRecords] = useState<CatalogImage[]>([]);
  const [imagesLoaded, setImagesLoaded] = useState(true);
  const [posterURL, setPosterURL] = useState("");
  const [backdropURL, setBackdropURL] = useState("");
  const [savingTitle, setSavingTitle] = useState(false);
  const [titleReload, setTitleReload] = useState(0);
  const [seasons, setSeasons] = useState<Season[]>([]);
  const [selectedSeason, setSelectedSeason] = useState<Season | null>(null);
  const [seasonNumber, setSeasonNumber] = useState("1");
  const [seasonName, setSeasonName] = useState("Season 1");
  const [seasonDate, setSeasonDate] = useState("");
  const [episodes, setEpisodes] = useState<Episode[]>([]);
  const [episodeDraft, setEpisodeDraft] = useState<EpisodeDraft>(emptyEpisode);
  const [editingEpisodeID, setEditingEpisodeID] = useState("");
  const [genreName, setGenreName] = useState("");
  const [genreSlug, setGenreSlug] = useState("");
  const [editingGenreID, setEditingGenreID] = useState("");
  const [personName, setPersonName] = useState("");
  const [personBiography, setPersonBiography] = useState("");
  const [editingPersonID, setEditingPersonID] = useState("");
  const [personImageURL, setPersonImageURL] = useState("");
  const [personImageRecords, setPersonImageRecords] = useState<CatalogImage[]>([]);
  const [personImagesLoaded, setPersonImagesLoaded] = useState(true);
  const [subscriptionPlans, setSubscriptionPlans] = useState<SubscriptionPlan[]>([]);
  const [loadingPlans, setLoadingPlans] = useState(false);
  const [savingPlan, setSavingPlan] = useState(false);
  const [planCode, setPlanCode] = useState("free");
  const [planName, setPlanName] = useState("Free Demo");
  const [planDescription, setPlanDescription] = useState("Free access for the Cinama demo.");
  const [planDuration, setPlanDuration] = useState("30");
  const [planCanPlay, setPlanCanPlay] = useState(true);
  const titleRequestID = useRef(0);
  const personImageRequestID = useRef(0);

  useEffect(() => {
    let active = true;
    const timer = window.setTimeout(() => {
      setLoadingTitles(true);
      api.listAdminTitles(token, { q: titleSearch.trim(), type: typeFilter, includeArchived, page })
        .then((result) => {
          if (!active) return;
          setTitles(result.titles);
          setTotalPages(Math.max(1, result.pagination.total_pages));
        })
        .catch((error) => onNotify(messageOf(error)))
        .finally(() => { if (active) setLoadingTitles(false); });
    }, 180);
    return () => { active = false; window.clearTimeout(timer); };
  }, [token, titleSearch, typeFilter, includeArchived, page, titleReload, onNotify]);

  useEffect(() => {
    let active = true;
    api.listGenres().then((result) => { if (active) setGenres(result.genres); }).catch((error) => onNotify(messageOf(error)));
    return () => { active = false; };
  }, [titleReload, onNotify]);

  useEffect(() => {
    let active = true;
    const timer = window.setTimeout(() => {
      api.listPeople(personSearch.trim()).then((result) => { if (active) setPeople(result.people); }).catch((error) => onNotify(messageOf(error)));
    }, 180);
    return () => { active = false; window.clearTimeout(timer); };
  }, [personSearch, onNotify]);

  useEffect(() => {
    if (tab !== "subscriptions") return;
    let active = true;
    setLoadingPlans(true);
    api.listSubscriptionPlans()
      .then((result) => { if (active) setSubscriptionPlans(result.plans); })
      .catch((error) => { if (active) onNotify(messageOf(error)); })
      .finally(() => { if (active) setLoadingPlans(false); });
    return () => { active = false; };
  }, [tab, onNotify]);

  useEffect(() => {
    if (!selectedTitle || selectedTitle.type !== "series") {
      setSeasons([]);
      setSelectedSeason(null);
      setEpisodes([]);
      return;
    }
    let active = true;
    api.listAdminSeasons(token, selectedTitle.id, true)
      .then((result) => { if (active) setSeasons(result.seasons); })
      .catch((error) => onNotify(messageOf(error)));
    return () => { active = false; };
  }, [selectedTitle?.id, selectedTitle?.type, token, titleReload, onNotify]);

  const personOptions = useMemo(() => {
    const current = castDraft.map((member) => ({ id: member.person_id, name: member.name, biography: "" }));
    return [...current, ...people.filter((person) => !current.some((item) => item.id === person.id))];
  }, [castDraft, people]);

  function resetEditor() {
    titleRequestID.current += 1;
    setSelectedTitle(null);
    setCreatingTitle(true);
    setTitleDraft({ ...emptyTitle });
    setCastDraft([]);
    setSelectedGenres([]);
    setImageRecords([]);
    setImagesLoaded(true);
    setPosterURL("");
    setBackdropURL("");
    setSelectedSeason(null);
    setSeasons([]);
    setEpisodes([]);
  }

  async function openTitle(id: string) {
    const requestID = ++titleRequestID.current;
    setImagesLoaded(false);
    try {
      const title = await api.getAdminTitle(token, id);
      if (requestID !== titleRequestID.current) return;
      setSelectedTitle(title);
      setCreatingTitle(false);
      setTitleDraft({
        type: title.type,
        title: title.title,
        description: title.description,
        release_date: title.release_date ?? "",
        runtime_minutes: title.runtime_minutes?.toString() ?? "",
        maturity_rating: title.maturity_rating ?? "",
        video_url: title.video_url ?? "",
        is_featured: title.is_featured,
      });
      setSelectedGenres((title.genres ?? []).map((genre) => genre.id));
      setCastDraft((title.cast ?? []).map((member) => ({
        person_id: member.person_id,
        name: member.name,
        role: member.role,
        character_name: member.character_name ?? "",
        billing_order: member.billing_order,
      })));
      setSelectedSeason(null);
      setEpisodes([]);
      let images: CatalogImage[] = [];
      if (!title.archived) {
        try {
          images = (await api.listCatalogImages("titles", title.id)).images;
          if (requestID !== titleRequestID.current) return;
          setImagesLoaded(true);
        } catch {
          if (requestID !== titleRequestID.current) return;
          setImagesLoaded(false);
        }
      } else {
        setImagesLoaded(true);
      }
      setImageRecords(images);
      setPosterURL(images.find((image) => image.image_type === "poster" && image.is_primary)?.url ?? title.poster_url ?? "");
      setBackdropURL(images.find((image) => image.image_type === "backdrop" && image.is_primary)?.url ?? title.backdrop_url ?? "");
    } catch (error) {
      if (requestID === titleRequestID.current) onNotify(messageOf(error));
    }
  }

  async function saveImages(ownerID: string, previous: CatalogImage[], previousPoster: string, previousBackdrop: string, archived: boolean) {
    if (archived) return;
    for (const [imageType, nextURL, previousURL] of [
      ["poster", posterURL.trim(), previousPoster] as const,
      ["backdrop", backdropURL.trim(), previousBackdrop] as const,
    ]) {
      if (nextURL === previousURL) continue;
      const matching = previous.filter((image) => image.image_type === imageType);
      if (!nextURL) {
        for (const image of matching) await api.deleteAdminImage(token, image.id);
      } else {
        const primary = matching.find((image) => image.is_primary) ?? matching[0];
        if (primary) await api.updateAdminImage(token, primary.id, { url: nextURL, is_primary: true });
        else await api.createAdminImage(token, "titles", ownerID, {
          image_type: imageType,
          url: nextURL,
          alt_text: `${titleDraft.title} ${imageType}`,
          sort_order: 0,
          is_primary: true,
        });
      }
    }
  }

  async function submitTitle(event: FormEvent) {
    event.preventDefault();
    if (!creatingTitle && !selectedTitle?.archived && !imagesLoaded) {
      onNotify("Artwork could not be loaded. Reopen this title before changing its images.");
      return;
    }
    if (!titleDraft.title.trim() || !titleDraft.release_date) {
      onNotify("A title and release date are required.");
      return;
    }
    setSavingTitle(true);
    let persistedTitleID: string | undefined;
    try {
      const cast: AdminCastInput[] = castDraft.filter((member) => member.person_id && member.role.trim()).map((member) => ({
        person_id: member.person_id,
        role: member.role.trim(),
        character_name: member.character_name?.trim() || null,
        billing_order: member.billing_order,
      }));
      let titleID = selectedTitle?.id;
      let originalImages = imageRecords;
      let originalPoster = selectedTitle?.poster_url ?? "";
      let originalBackdrop = selectedTitle?.backdrop_url ?? "";
      if (creatingTitle) {
        const created = await api.createAdminTitle(token, {
          type: titleDraft.type,
          title: titleDraft.title.trim(),
          description: titleDraft.description.trim(),
          release_date: titleDraft.release_date,
          runtime_minutes: titleDraft.type === "movie" ? toOptionalNumber(titleDraft.runtime_minutes) : null,
          maturity_rating: titleDraft.maturity_rating.trim() || null,
          video_url: titleDraft.type === "movie" ? titleDraft.video_url.trim() || null : null,
          is_featured: titleDraft.is_featured,
          genre_ids: selectedGenres,
          cast,
        });
        titleID = created.id;
        originalImages = [];
        originalPoster = "";
        originalBackdrop = "";
      } else if (selectedTitle) {
        await api.updateAdminTitle(token, selectedTitle.id, {
          title: titleDraft.title.trim(),
          description: titleDraft.description.trim(),
          release_date: titleDraft.release_date,
          runtime_minutes: titleDraft.type === "movie" ? toOptionalNumber(titleDraft.runtime_minutes) : null,
          maturity_rating: titleDraft.maturity_rating.trim() || null,
          video_url: titleDraft.type === "movie" ? titleDraft.video_url.trim() || null : null,
          is_featured: titleDraft.is_featured,
          genre_ids: selectedGenres,
          cast,
        });
      }
      if (!titleID) throw new Error("The catalog item was saved without an ID.");
      persistedTitleID = titleID;
      await saveImages(titleID, originalImages, originalPoster, originalBackdrop, selectedTitle?.archived ?? false);
      onNotify(creatingTitle ? "Catalog item created." : "Catalog item saved.");
      setTitleReload((value) => value + 1);
      await openTitle(titleID);
    } catch (error) {
      if (persistedTitleID) {
        setTitleReload((value) => value + 1);
        await openTitle(persistedTitleID);
        onNotify(`Catalog fields were saved, but artwork may not have been: ${messageOf(error)}`);
      } else {
        onNotify(messageOf(error));
      }
    } finally {
      setSavingTitle(false);
    }
  }

  async function toggleTitleArchive() {
    if (!selectedTitle) return;
    const action = selectedTitle.archived ? "restore" : "archive";
    if (!window.confirm(`${action === "archive" ? "Archive" : "Restore"} “${selectedTitle.title}”?`)) return;
    try {
      await api.updateAdminTitle(token, selectedTitle.id, { archived: !selectedTitle.archived });
      onNotify(`Title ${action}d.`);
      setTitleReload((value) => value + 1);
      await openTitle(selectedTitle.id);
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function loadSeason(season: Season) {
    setSelectedSeason(season);
    try {
      const result = await api.listAdminEpisodes(token, season.id, true);
      setEpisodes(result.episodes);
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function createSeason(event: FormEvent) {
    event.preventDefault();
    if (!selectedTitle) return;
    try {
      const season = await api.createAdminSeason(token, selectedTitle.id, {
        season_number: Number(seasonNumber), name: seasonName.trim(), release_date: seasonDate || null,
      });
      onNotify("Season created.");
      setSeasonNumber((Number(seasonNumber) + 1).toString());
      setSeasonName(`Season ${Number(seasonNumber) + 1}`);
      setSeasonDate("");
      setTitleReload((value) => value + 1);
      await loadSeason(season);
      setSeasons((current) => current.some((item) => item.id === season.id) ? current : [...current, season].sort((a, b) => a.season_number - b.season_number));
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function saveSeason() {
    if (!selectedSeason) return;
    try {
      const updated = await api.updateAdminSeason(token, selectedSeason.id, {
        season_number: selectedSeason.season_number,
        name: selectedSeason.name,
        release_date: selectedSeason.release_date || null,
      });
      setSelectedSeason(updated);
      setSeasons((current) => current.map((season) => season.id === updated.id ? updated : season));
      onNotify("Season saved.");
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function toggleSeasonArchive(season: Season) {
    const archived = !season.archived;
    if (!window.confirm(`${archived ? "Archive" : "Restore"} ${season.name}?`)) return;
    try {
      const updated = await api.updateAdminSeason(token, season.id, { archived });
      setSeasons((current) => current.map((item) => item.id === season.id ? updated : item));
      if (selectedSeason?.id === season.id) setSelectedSeason(updated);
      onNotify(`Season ${archived ? "archived" : "restored"}.`);
    } catch (error) { onNotify(messageOf(error)); }
  }

  function editEpisode(episode: Episode) {
    setEditingEpisodeID(episode.id);
    setEpisodeDraft({
      episode_number: episode.episode_number.toString(),
      title: episode.title,
      description: episode.description,
      release_date: episode.release_date ?? "",
      runtime_minutes: episode.runtime_minutes?.toString() ?? "",
      video_url: episode.video_url ?? "",
    });
  }

  async function submitEpisode(event: FormEvent) {
    event.preventDefault();
    if (!selectedSeason) return;
    try {
      const body = {
        episode_number: Number(episodeDraft.episode_number),
        title: episodeDraft.title.trim(),
        description: episodeDraft.description.trim(),
        release_date: episodeDraft.release_date || null,
        runtime_minutes: toOptionalNumber(episodeDraft.runtime_minutes),
        video_url: episodeDraft.video_url.trim() || null,
      };
      if (editingEpisodeID) await api.updateAdminEpisode(token, editingEpisodeID, body);
      else await api.createAdminEpisode(token, selectedSeason.id, body);
      setEditingEpisodeID("");
      setEpisodeDraft({ ...emptyEpisode, episode_number: (episodes.length + 1).toString() });
      setEpisodes((await api.listAdminEpisodes(token, selectedSeason.id, true)).episodes);
      onNotify(editingEpisodeID ? "Episode saved." : "Episode created.");
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function toggleEpisodeArchive(episode: Episode) {
    const archived = !episode.archived;
    if (!window.confirm(`${archived ? "Archive" : "Restore"} “${episode.title}”?`)) return;
    try {
      await api.updateAdminEpisode(token, episode.id, { archived });
      if (selectedSeason) setEpisodes((await api.listAdminEpisodes(token, selectedSeason.id, true)).episodes);
      onNotify(`Episode ${archived ? "archived" : "restored"}.`);
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function submitGenre(event: FormEvent) {
    event.preventDefault();
    try {
      if (editingGenreID) await api.updateAdminGenre(token, editingGenreID, { name: genreName.trim(), slug: genreSlug.trim() });
      else await api.createAdminGenre(token, genreName.trim(), genreSlug.trim());
      setGenreName(""); setGenreSlug(""); setEditingGenreID("");
      setGenres((await api.listGenres()).genres);
      onNotify(editingGenreID ? "Genre saved." : "Genre created.");
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function submitPlan(event: FormEvent) {
    event.preventDefault();
    setSavingPlan(true);
    try {
      const { plan } = await api.createAdminSubscriptionPlan(token, {
        code: planCode.trim(),
        name: planName.trim(),
        description: planDescription.trim(),
        duration_days: Number(planDuration),
        can_play: planCanPlay,
      });
      setSubscriptionPlans((current) => [...current, plan].sort((left, right) => left.duration_days - right.duration_days || left.name.localeCompare(right.name)));
      setPlanCode("");
      setPlanName("");
      setPlanDescription("");
      setPlanDuration("30");
      setPlanCanPlay(true);
      onNotify("Free plan created.");
    } catch (error) { onNotify(messageOf(error)); }
    finally { setSavingPlan(false); }
  }

  async function deleteGenre(genre: Genre) {
    if (!window.confirm(`Permanently delete genre “${genre.name}”? It cannot be deleted while titles use it.`)) return;
    try {
      await api.deleteAdminGenre(token, genre.id);
      setGenres((await api.listGenres()).genres);
      onNotify("Genre deleted.");
    } catch (error) { onNotify(messageOf(error)); }
  }

  async function submitPerson(event: FormEvent) {
    event.preventDefault();
    if (editingPersonID && !personImagesLoaded) {
      onNotify("The profile image could not be loaded. Reopen this person before changing the image.");
      return;
    }
    let persistedPersonID = "";
    try {
      let personID = editingPersonID;
      if (editingPersonID) await api.updateAdminPerson(token, editingPersonID, { name: personName.trim(), biography: personBiography.trim() });
      else personID = (await api.createAdminPerson(token, personName.trim(), personBiography.trim())).id;
      persistedPersonID = personID;
      const nextImageURL = personImageURL.trim();
      const currentImage = personImageRecords.find((image) => image.image_type === "profile" && image.is_primary) ?? personImageRecords.find((image) => image.image_type === "profile");
      const previousImageURL = currentImage?.url ?? "";
      if (nextImageURL !== previousImageURL) {
        const existing = personImageRecords.filter((image) => image.image_type === "profile");
        if (!nextImageURL) {
          for (const image of existing) await api.deleteAdminImage(token, image.id);
        } else if (currentImage) {
          await api.updateAdminImage(token, currentImage.id, { url: nextImageURL, is_primary: true });
        } else {
          await api.createAdminImage(token, "people", personID, { image_type: "profile", url: nextImageURL, alt_text: `${personName.trim()} profile image`, is_primary: true, sort_order: 0 });
        }
      }
      setPersonName(""); setPersonBiography(""); setEditingPersonID("");
      setPersonImageURL(""); setPersonImageRecords([]); setPersonImagesLoaded(true);
      try { setPeople((await api.listPeople(personSearch.trim())).people); } catch { /* the people list effect will retry on the next search */ }
      onNotify(editingPersonID ? "Person saved." : "Person created.");
    } catch (error) {
      if (persistedPersonID) {
        setEditingPersonID(persistedPersonID);
        setPersonImagesLoaded(false);
        onNotify(`Person details were saved, but the profile image may not have been: ${messageOf(error)}`);
        try { setPeople((await api.listPeople(personSearch.trim())).people); } catch { /* leave the current people list visible */ }
      } else onNotify(messageOf(error));
    }
  }

  async function editPerson(person: Person) {
    const requestID = ++personImageRequestID.current;
    setEditingPersonID(person.id);
    setPersonName(person.name);
    setPersonBiography(person.biography);
    setPersonImageURL(person.profile_image_url ?? "");
    setPersonImageRecords([]);
    setPersonImagesLoaded(false);
    try {
      const result = await api.listCatalogImages("people", person.id);
      if (requestID !== personImageRequestID.current) return;
      setPersonImageRecords(result.images);
      setPersonImageURL(result.images.find((image) => image.image_type === "profile" && image.is_primary)?.url ?? person.profile_image_url ?? "");
      setPersonImagesLoaded(true);
    } catch (error) {
      if (requestID === personImageRequestID.current) {
        onNotify(messageOf(error));
        setPersonImagesLoaded(false);
      }
    }
  }

  async function deletePerson(person: Person) {
    if (!window.confirm(`Permanently delete “${person.name}”? Remove their credits first if they are still referenced.`)) return;
    try {
      await api.deleteAdminPerson(token, person.id);
      setPeople((await api.listPeople(personSearch.trim())).people);
      onNotify("Person deleted.");
    } catch (error) { onNotify(messageOf(error)); }
  }

  return <section className="admin-workspace">
    <header className="admin-heading">
      <div>
        <p className="eyebrow">CATALOG CONTROL</p>
        <h1>Admin studio</h1>
        <p>Manage titles, artwork, stream links, genres, credits, seasons, and episodes.</p>
      </div>
      <div className="admin-heading-actions">
        <button className="button button-outline" onClick={onBack}>Back to Cinama</button>
        <button className="button button-glass" onClick={onSignOut}>Sign out</button>
      </div>
    </header>

    <nav className="admin-tabs" aria-label="Admin management">
      {(["titles", "genres", "people", "subscriptions"] as const).map((item) => <button key={item} className={tab === item ? "admin-tab active" : "admin-tab"} onClick={() => setTab(item)}>{item}</button>)}
    </nav>

    {tab === "titles" ? <div className="admin-layout">
      <aside className="admin-library">
        <div className="admin-library-heading"><div><span className="eyebrow">CATALOG</span><strong>Titles</strong></div><button className="button button-primary" onClick={resetEditor}>+ New</button></div>
        <input className="admin-control" value={titleSearch} onChange={(event) => { setTitleSearch(event.target.value); setPage(1); }} placeholder="Search titles…" />
        <div className="admin-filter-row">
          <select className="admin-control" value={typeFilter} onChange={(event) => { setTypeFilter(event.target.value); setPage(1); }}><option value="">All types</option><option value="movie">Movies</option><option value="series">Series</option></select>
          <label className="admin-check compact"><input type="checkbox" checked={includeArchived} onChange={(event) => { setIncludeArchived(event.target.checked); setPage(1); }} /><span>Archived</span></label>
        </div>
        <div className="admin-title-list">
          {loadingTitles ? <p className="admin-muted">Loading catalog…</p> : titles.length ? titles.map((title) => <button key={title.id} className={`admin-title-row ${selectedTitle?.id === title.id ? "selected" : ""}`} onClick={() => void openTitle(title.id)}>
            <span className="admin-row-poster">{title.poster_url ? <img src={title.poster_url} alt="" /> : <span>{title.type === "movie" ? "FILM" : "SERIES"}</span>}</span>
            <span className="admin-row-copy"><strong>{title.title}</strong><small>{title.type} · {title.release_date || "No release date"}</small></span>
            {title.is_featured && <span className="admin-featured-badge">Featured</span>}
            {title.archived && <span className="admin-archived-badge">Archived</span>}
          </button>) : <div className="admin-empty">No catalog items match.</div>}
        </div>
        <div className="admin-pagination"><button className="button button-outline" disabled={page <= 1} onClick={() => setPage((value) => value - 1)}>Previous</button><span>{page} / {totalPages}</span><button className="button button-outline" disabled={page >= totalPages} onClick={() => setPage((value) => value + 1)}>Next</button></div>
      </aside>

      <div className="admin-editor">
        {!selectedTitle && !creatingTitle ? <div className="admin-welcome"><span className="admin-welcome-mark">C</span><h2>Select a title to edit</h2><p>Or create a movie or series to start building your catalog.</p><button className="button button-primary" onClick={resetEditor}>Create a title</button></div> : <>
          <div className="admin-editor-top"><div><p className="eyebrow">{creatingTitle ? "NEW CATALOG ITEM" : selectedTitle?.archived ? "ARCHIVED ITEM" : "EDIT CATALOG"}</p><h2>{creatingTitle ? "Create title" : selectedTitle?.title}</h2></div>{selectedTitle && <div className="admin-editor-actions"><button className="button button-outline" onClick={() => void toggleTitleArchive()}>{selectedTitle.archived ? "Restore" : "Archive"}</button><button className="button button-outline" onClick={() => void openTitle(selectedTitle.id)}>Discard changes</button></div>}</div>
          <form className="admin-form" onSubmit={(event) => void submitTitle(event)}>
            <div className="admin-form-grid">
              <AdminField label="Content type"><select className="admin-control" value={titleDraft.type} disabled={!creatingTitle} onChange={(event) => setTitleDraft((current) => ({ ...current, type: event.target.value as "movie" | "series" }))}><option value="movie">Movie</option><option value="series">Series</option></select></AdminField>
              <AdminField label="Title"><input className="admin-control" required value={titleDraft.title} onChange={(event) => setTitleDraft((current) => ({ ...current, title: event.target.value }))} /></AdminField>
              <AdminField label="Release date"><input className="admin-control" type="date" required value={titleDraft.release_date} onChange={(event) => setTitleDraft((current) => ({ ...current, release_date: event.target.value }))} /></AdminField>
              <AdminField label="Maturity rating"><input className="admin-control" value={titleDraft.maturity_rating} placeholder="e.g. PG-13" onChange={(event) => setTitleDraft((current) => ({ ...current, maturity_rating: event.target.value }))} /></AdminField>
              {titleDraft.type === "movie" && <AdminField label="Runtime (minutes)"><input className="admin-control" type="number" min="1" value={titleDraft.runtime_minutes} onChange={(event) => setTitleDraft((current) => ({ ...current, runtime_minutes: event.target.value }))} /></AdminField>}
            </div>
            <label className="admin-check admin-featured-check"><input type="checkbox" checked={titleDraft.is_featured} onChange={(event) => setTitleDraft((current) => ({ ...current, is_featured: event.target.checked }))} /><span><strong>Show in home slider</strong><small>Featured titles rotate automatically every five seconds.</small></span></label>
            <AdminField label="Synopsis"><textarea className="admin-control admin-textarea" rows={4} value={titleDraft.description} onChange={(event) => setTitleDraft((current) => ({ ...current, description: event.target.value }))} /></AdminField>
            {titleDraft.type === "movie" && <AdminField label="HLS / video URL"><input className="admin-control" type="url" placeholder="https://…/master.m3u8" value={titleDraft.video_url} onChange={(event) => setTitleDraft((current) => ({ ...current, video_url: event.target.value }))} /></AdminField>}

            <div className="admin-subsection"><div className="admin-subsection-heading"><div><h3>Artwork</h3><p>Use direct image URLs; primary artwork appears in catalog cards and details.</p></div></div><div className="admin-form-grid"><AdminField label="Portrait poster URL"><input className="admin-control" type="url" disabled={Boolean(selectedTitle?.archived)} value={posterURL} onChange={(event) => setPosterURL(event.target.value)} placeholder="https://…/poster.jpg" /></AdminField><AdminField label="Landscape backdrop URL"><input className="admin-control" type="url" disabled={Boolean(selectedTitle?.archived)} value={backdropURL} onChange={(event) => setBackdropURL(event.target.value)} placeholder="https://…/backdrop.jpg" /></AdminField></div>{selectedTitle?.archived && <p className="admin-inline-note">Restore this title before changing its artwork.</p>}</div>

            <div className="admin-subsection"><div className="admin-subsection-heading"><div><h3>Genres</h3><p>Select one or more genres for this title.</p></div></div><div className="admin-genre-picker">{genres.map((genre) => <label key={genre.id} className="admin-check"><input type="checkbox" checked={selectedGenres.includes(genre.id)} onChange={(event) => setSelectedGenres((current) => event.target.checked ? [...current, genre.id] : current.filter((id) => id !== genre.id))} /><span>{genre.name}</span></label>)}{!genres.length && <span className="admin-muted">Create genres in the Genres tab.</span>}</div></div>

            <div className="admin-subsection"><div className="admin-subsection-heading"><div><h3>Cast &amp; crew</h3><p>Choose people from the catalog and add a role or character.</p></div><button type="button" className="button button-outline" onClick={() => setCastDraft((current) => [...current, { person_id: "", name: "", role: "actor", character_name: "", billing_order: current.length + 1 }])}>+ Add credit</button></div>
              {castDraft.map((member, index) => <div className="admin-credit-row" key={`${member.person_id}-${index}`}><select className="admin-control" value={member.person_id} onChange={(event) => { const person = personOptions.find((item) => item.id === event.target.value); setCastDraft((current) => current.map((item, row) => row === index ? { ...item, person_id: event.target.value, name: person?.name ?? "" } : item)); }}><option value="">Select person</option>{personOptions.map((person) => <option key={person.id} value={person.id}>{person.name}</option>)}</select><input className="admin-control" value={member.role} placeholder="Role" onChange={(event) => setCastDraft((current) => current.map((item, row) => row === index ? { ...item, role: event.target.value } : item))} /><input className="admin-control" value={member.character_name ?? ""} placeholder="Character / credit" onChange={(event) => setCastDraft((current) => current.map((item, row) => row === index ? { ...item, character_name: event.target.value } : item))} /><input className="admin-control admin-billing" type="number" min="1" aria-label="Billing order" value={member.billing_order} onChange={(event) => setCastDraft((current) => current.map((item, row) => row === index ? { ...item, billing_order: Number(event.target.value) } : item))} /><button type="button" className="admin-icon-remove" aria-label="Remove credit" onClick={() => setCastDraft((current) => current.filter((_, row) => row !== index))}>×</button></div>)}
            </div>

            <div className="admin-form-footer"><span className="admin-muted">Catalog write access is enforced by the API.</span><button className="button button-primary" type="submit" disabled={savingTitle}>{savingTitle ? "Saving…" : creatingTitle ? "Create catalog item" : "Save changes"}</button></div>
          </form>

          {selectedTitle?.type === "series" && !creatingTitle && <section className="admin-subsection admin-season-area"><div className="admin-subsection-heading"><div><h3>Seasons &amp; episodes</h3><p>Video links belong to individual episodes.</p></div></div>
            <form className="admin-inline-create" onSubmit={(event) => void createSeason(event)}><input className="admin-control" type="number" min="1" value={seasonNumber} onChange={(event) => setSeasonNumber(event.target.value)} aria-label="Season number" /><input className="admin-control" value={seasonName} onChange={(event) => setSeasonName(event.target.value)} placeholder="Season name" required /><input className="admin-control" type="date" value={seasonDate} onChange={(event) => setSeasonDate(event.target.value)} aria-label="Season release date" /><button className="button button-outline" type="submit">Add season</button></form>
            <div className="admin-season-list">{seasons.map((season) => <div key={season.id} className={`admin-season-card ${selectedSeason?.id === season.id ? "selected" : ""}`}><button className="admin-season-select" onClick={() => void loadSeason(season)}><strong>{season.name}</strong><small>Season {season.season_number}{season.archived ? " · archived" : ""}</small></button><button className="admin-small-action" onClick={() => void toggleSeasonArchive(season)}>{season.archived ? "Restore" : "Archive"}</button></div>)}</div>
            {selectedSeason && <div className="admin-episode-area"><div className="admin-subsection-heading"><div><h4>{selectedSeason.name} episodes</h4><p>Click an episode to edit its details and stream URL.</p></div><button className="admin-small-action" onClick={() => { setEditingEpisodeID(""); setEpisodeDraft({ ...emptyEpisode, episode_number: (episodes.length + 1).toString() }); }}>New episode</button></div>
              <div className="admin-inline-create admin-season-edit"><input className="admin-control" type="number" min="1" value={selectedSeason.season_number} onChange={(event) => setSelectedSeason((current) => current ? { ...current, season_number: Number(event.target.value) } : current)} aria-label="Season number" /><input className="admin-control" value={selectedSeason.name} onChange={(event) => setSelectedSeason((current) => current ? { ...current, name: event.target.value } : current)} aria-label="Season name" /><input className="admin-control" type="date" value={selectedSeason.release_date ?? ""} onChange={(event) => setSelectedSeason((current) => current ? { ...current, release_date: event.target.value || null } : current)} aria-label="Season release date" /><button className="button button-outline" type="button" onClick={() => void saveSeason()}>Save season</button></div>
              <div className="admin-episode-list">{episodes.map((episode) => <div key={episode.id} className="admin-episode-row"><button onClick={() => editEpisode(episode)}><strong>{episode.episode_number}. {episode.title}</strong><small>{episode.video_url ? "HLS link assigned" : "No video link"}{episode.archived ? " · archived" : ""}</small></button><button className="admin-small-action" onClick={() => void toggleEpisodeArchive(episode)}>{episode.archived ? "Restore" : "Archive"}</button></div>)}</div>
              <form className="admin-episode-form" onSubmit={(event) => void submitEpisode(event)}><div className="admin-form-grid"><AdminField label="Episode #"><input className="admin-control" type="number" min="1" required value={episodeDraft.episode_number} onChange={(event) => setEpisodeDraft((current) => ({ ...current, episode_number: event.target.value }))} /></AdminField><AdminField label="Episode title"><input className="admin-control" required value={episodeDraft.title} onChange={(event) => setEpisodeDraft((current) => ({ ...current, title: event.target.value }))} /></AdminField><AdminField label="Release date"><input className="admin-control" type="date" value={episodeDraft.release_date} onChange={(event) => setEpisodeDraft((current) => ({ ...current, release_date: event.target.value }))} /></AdminField><AdminField label="Runtime (minutes)"><input className="admin-control" type="number" min="1" value={episodeDraft.runtime_minutes} onChange={(event) => setEpisodeDraft((current) => ({ ...current, runtime_minutes: event.target.value }))} /></AdminField></div><AdminField label="Synopsis"><textarea className="admin-control admin-textarea" rows={2} value={episodeDraft.description} onChange={(event) => setEpisodeDraft((current) => ({ ...current, description: event.target.value }))} /></AdminField><AdminField label="HLS / video URL"><input className="admin-control" type="url" value={episodeDraft.video_url} placeholder="https://…/master.m3u8" onChange={(event) => setEpisodeDraft((current) => ({ ...current, video_url: event.target.value }))} /></AdminField><button className="button button-primary" type="submit">{editingEpisodeID ? "Save episode" : "Create episode"}</button></form>
            </div>}
          </section>}
        </>}
      </div>
    </div> : tab === "genres" ? <div className="admin-manager-grid">
      <form className="admin-manager-form" onSubmit={(event) => void submitGenre(event)}><p className="eyebrow">{editingGenreID ? "EDIT GENRE" : "NEW GENRE"}</p><h2>{editingGenreID ? "Update genre" : "Create genre"}</h2><AdminField label="Name"><input className="admin-control" required value={genreName} onChange={(event) => setGenreName(event.target.value)} placeholder="Science Fiction" /></AdminField><AdminField label="Slug"><input className="admin-control" required value={genreSlug} onChange={(event) => setGenreSlug(event.target.value)} placeholder="science-fiction" /></AdminField><div className="admin-form-footer"><button className="button button-primary" type="submit">{editingGenreID ? "Save genre" : "Create genre"}</button>{editingGenreID && <button className="button button-outline" type="button" onClick={() => { setEditingGenreID(""); setGenreName(""); setGenreSlug(""); }}>Cancel</button>}</div></form>
      <div className="admin-manager-list"><div className="admin-subsection-heading"><div><p className="eyebrow">TAXONOMY</p><h2>Genres <small>{genres.length}</small></h2></div></div>{genres.map((genre) => <div className="admin-manager-row" key={genre.id}><div><strong>{genre.name}</strong><small>/{genre.slug}</small></div><div><button className="admin-small-action" onClick={() => { setEditingGenreID(genre.id); setGenreName(genre.name); setGenreSlug(genre.slug); }}>Edit</button><button className="admin-small-action danger" onClick={() => void deleteGenre(genre)}>Delete</button></div></div>)}</div>
    </div> : tab === "subscriptions" ? <div className="admin-manager-grid">
      <form className="admin-manager-form" onSubmit={(event) => void submitPlan(event)}><p className="eyebrow">FREE DEMO ACCESS</p><h2>Create a free plan</h2><p className="admin-inline-note">Payment and paid plans are not part of this demo. The plan code “free” is used by the viewer’s Activate Free Pass button.</p><AdminField label="Plan code"><input className="admin-control" required maxLength={50} pattern="[a-z0-9]+(-[a-z0-9]+)*" value={planCode} onChange={(event) => setPlanCode(event.target.value)} placeholder="free" /></AdminField><AdminField label="Plan name"><input className="admin-control" required maxLength={100} value={planName} onChange={(event) => setPlanName(event.target.value)} placeholder="Free Demo" /></AdminField><AdminField label="Description"><textarea className="admin-control admin-textarea" rows={3} maxLength={2000} value={planDescription} onChange={(event) => setPlanDescription(event.target.value)} /></AdminField><AdminField label="Duration (days)"><input className="admin-control" type="number" min="1" max="3650" required value={planDuration} onChange={(event) => setPlanDuration(event.target.value)} /></AdminField><label className="admin-check"><input type="checkbox" checked={planCanPlay} onChange={(event) => setPlanCanPlay(event.target.checked)} /><span>Grants playback access</span></label><div className="admin-form-footer"><button className="button button-primary" type="submit" disabled={savingPlan}>{savingPlan ? "Creating…" : "Create free plan"}</button></div></form>
      <div className="admin-manager-list"><div className="admin-subsection-heading"><div><p className="eyebrow">AVAILABLE PLANS</p><h2>Subscription plans <small>{subscriptionPlans.length}</small></h2></div></div>{loadingPlans ? <p className="admin-muted">Loading plans…</p> : subscriptionPlans.length ? subscriptionPlans.map((plan) => <div className="admin-manager-row" key={plan.id}><div><strong>{plan.name} · {plan.duration_days} days</strong><small>{plan.code} · {plan.can_play ? "Playback enabled" : "No playback access"}</small></div><span className="admin-featured-badge">Free</span></div>) : <div className="admin-empty">No plans exist. Create the “free” plan to enable subscriptions.</div>}</div>
    </div> : <div className="admin-manager-grid">
      <form className="admin-manager-form" onSubmit={(event) => void submitPerson(event)}><p className="eyebrow">{editingPersonID ? "EDIT PERSON" : "NEW PERSON"}</p><h2>{editingPersonID ? "Update person" : "Create person"}</h2><AdminField label="Name"><input className="admin-control" required value={personName} onChange={(event) => setPersonName(event.target.value)} placeholder="Performer or creator name" /></AdminField><AdminField label="Biography"><textarea className="admin-control admin-textarea" rows={5} value={personBiography} onChange={(event) => setPersonBiography(event.target.value)} /></AdminField><AdminField label="Profile image URL"><input className="admin-control" type="url" value={personImageURL} disabled={Boolean(editingPersonID && !personImagesLoaded)} onChange={(event) => setPersonImageURL(event.target.value)} placeholder="https://…/portrait.jpg" /></AdminField><div className="admin-form-footer"><button className="button button-primary" type="submit" disabled={Boolean(editingPersonID && !personImagesLoaded)}>{editingPersonID ? "Save person" : "Create person"}</button>{editingPersonID && <button className="button button-outline" type="button" onClick={() => { setEditingPersonID(""); setPersonName(""); setPersonBiography(""); setPersonImageURL(""); setPersonImageRecords([]); setPersonImagesLoaded(true); }}>Cancel</button>}</div></form>
      <div className="admin-manager-list"><div className="admin-subsection-heading"><div><p className="eyebrow">CATALOG PEOPLE</p><h2>People</h2></div></div><input className="admin-control" value={personSearch} onChange={(event) => setPersonSearch(event.target.value)} placeholder="Search people…" />{people.map((person) => <div className="admin-manager-row" key={person.id}><div><strong>{person.name}</strong><small>{person.biography || "No biography"}</small></div><div><button className="admin-small-action" onClick={() => void editPerson(person)}>Edit</button><button className="admin-small-action danger" onClick={() => void deletePerson(person)}>Delete</button></div></div>)}{!people.length && <div className="admin-empty">No people found.</div>}</div>
    </div>}
  </section>;
}