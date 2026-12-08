const API_BASE = "/api/v1";

export interface User {
  id: string;
  email: string;
  role: string;
  created_at: string;
  updated_at: string;
}

export interface LoginResponse {
  access_token: string;
  token_type: string;
  expires_at: string;
  user: User;
}

export interface Title {
  id: string;
  type: "movie" | "series";
  title: string;
  description: string;
  release_date: string;
  runtime_minutes?: number;
  maturity_rating?: string;
  poster_url?: string;
  backdrop_url?: string;
  is_featured: boolean;
  genres?: Genre[];
  cast?: CastMember[];
}

export interface AdminTitle extends Title {
  video_url?: string | null;
  archived: boolean;
  created_at?: string;
  updated_at?: string;
}

export interface AdminTitlePage {
  titles: AdminTitle[];
  pagination: PageMetadata;
}

export interface Genre {
  id: string;
  name: string;
  slug: string;
}

export interface Person {
  id: string;
  name: string;
  biography: string;
  profile_image_url?: string;
  credits?: PersonCredit[];
}

export interface PersonCredit {
  title: Title;
  role: string;
  character_name?: string;
}

export interface SubscriptionPlan {
  id: string;
  code: string;
  name: string;
  description: string;
  duration_days: number;
  is_free: boolean;
  can_play: boolean;
}

export interface CastMember {
  person_id: string;
  name: string;
  role: string;
  character_name?: string;
  billing_order: number;
}

export interface PageMetadata {
  page: number;
  page_size: number;
  total_count: number;
  total_pages: number;
}

export interface Review {
  id: string;
  title_id: string;
  profile_id: string;
  profile_name: string;
  rating: number;
  body: string;
  created_at: string;
  updated_at: string;
}

export interface ReviewPage {
  average_rating: number;
  review_count: number;
  reviews: Review[];
  pagination: PageMetadata;
}

export interface TitlePage {
  titles: Title[];
  pagination: PageMetadata;
}

export interface Profile {
  id: string;
  name: string;
  created_at: string;
  updated_at: string;
}

export interface SavedTitle {
  id: string;
  title: string;
  type: "movie" | "series";
  poster_url?: string;
  saved_at: string;
}

export interface SavedTitlesResponse {
  titles: SavedTitle[];
}

export interface SubscriptionStatus {
  has_playback_access: boolean;
  subscription: {
    id: string;
    status: string;
    ends_at: string;
    plan: { code: string; name: string };
  } | null;
}

export interface PlaybackSession {
  id: string;
  profile_id: string;
  content_type: "movie" | "episode";
  content_id: string;
  stream_url: string;
  started_at: string;
}

export interface Season {
  id: string;
  title_id: string;
  season_number: number;
  name: string;
  release_date?: string | null;
  archived?: boolean;
}

export interface Episode {
  id: string;
  season_id: string;
  episode_number: number;
  title: string;
  description: string;
  release_date?: string | null;
  runtime_minutes?: number;
  video_url?: string | null;
  archived?: boolean;
}

export interface CatalogImage {
  id: string;
  owner_type: string;
  owner_id: string;
  image_type: string;
  url: string;
  alt_text: string;
  attribution: string;
  source_url: string;
  license: string;
  sort_order: number;
  is_primary: boolean;
}

export interface AdminCastInput {
  person_id: string;
  role: string;
  character_name?: string | null;
  billing_order: number;
}

export class ApiError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

async function request<T>(
  path: string,
  options: { method?: string; token?: string; body?: unknown } = {},
): Promise<T> {
  const headers = new Headers();
  if (options.body !== undefined) headers.set("Content-Type", "application/json");
  if (options.token) headers.set("Authorization", `Bearer ${options.token}`);

  let response: Response;
  try {
    response = await fetch(`${API_BASE}${path}`, {
      method: options.method ?? "GET",
      headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    });
  } catch {
    throw new ApiError("Could not reach Cinama. Make sure the API is running.", 0);
  }

  const payload = response.status === 204 ? undefined : await response.json().catch(() => undefined);
  if (!response.ok) {
    const message =
      payload && typeof payload === "object" && "error" in payload && typeof payload.error === "string"
        ? payload.error
        : `Request failed (${response.status}).`;
    throw new ApiError(message, response.status);
  }
  return payload as T;
}

function queryString(values: Record<string, string | number | undefined>): string {
  const params = new URLSearchParams();
  Object.entries(values).forEach(([key, value]) => {
    if (value !== undefined && value !== "") params.set(key, String(value));
  });
  const query = params.toString();
  return query ? `?${query}` : "";
}

export const api = {
  listTitles(filters: {
    q?: string;
    type?: string;
    genre?: string;
    page?: number;
    pageSize?: number;
    sort?: "title" | "release_date" | "created_at";
  } = {}) {
    return request<TitlePage>(
      `/catalog/titles${queryString({
        q: filters.q,
        type: filters.type,
        genre: filters.genre,
        sort: filters.sort ?? "release_date",
        order: "desc",
        page: filters.page ?? 1,
        page_size: filters.pageSize ?? 24,
      })}`,
    );
  },
  listFeaturedTitles(limit = 5) {
    return request<{ titles: Title[] }>(`/catalog/featured${queryString({ limit })}`);
  },
  listGenres() {
    return request<{ genres: Genre[] }>("/catalog/genres");
  },
  getTitle(id: string) {
    return request<Title>(`/catalog/titles/${encodeURIComponent(id)}`);
  },
  getPerson(id: string) {
    return request<Person>(`/catalog/people/${encodeURIComponent(id)}`);
  },
  listReviews(titleID: string, page = 1, sort: "newest" | "highest" | "lowest" = "newest") {
    return request<ReviewPage>(`/catalog/titles/${encodeURIComponent(titleID)}/reviews${queryString({ page, page_size: 10, sort })}`);
  },
  getOwnReview(token: string, profileID: string, titleID: string) {
    return request<Review>(`/profiles/${encodeURIComponent(profileID)}/reviews/${encodeURIComponent(titleID)}`, { token });
  },
  createReview(token: string, profileID: string, titleID: string, rating: number, body: string) {
    return request<Review>(`/profiles/${encodeURIComponent(profileID)}/reviews/${encodeURIComponent(titleID)}`, {
      method: "POST",
      token,
      body: { rating, body },
    });
  },
  updateReview(token: string, profileID: string, titleID: string, rating: number, body: string) {
    return request<Review>(`/profiles/${encodeURIComponent(profileID)}/reviews/${encodeURIComponent(titleID)}`, {
      method: "PATCH",
      token,
      body: { rating, body },
    });
  },
  deleteReview(token: string, profileID: string, titleID: string) {
    return request<{ success: boolean; message: string }>(
      `/profiles/${encodeURIComponent(profileID)}/reviews/${encodeURIComponent(titleID)}`,
      { method: "DELETE", token },
    );
  },
  listSeasons(titleID: string) {
    return request<{ seasons: Season[] }>(`/catalog/titles/${encodeURIComponent(titleID)}/seasons`);
  },
  listEpisodes(seasonID: string) {
    return request<{ episodes: Episode[] }>(`/catalog/seasons/${encodeURIComponent(seasonID)}/episodes`);
  },
  register(email: string, password: string) {
    return request<{ user: User }>("/auth/register", {
      method: "POST",
      body: { email, password },
    });
  },
  login(email: string, password: string) {
    return request<LoginResponse>("/auth/login", {
      method: "POST",
      body: { email, password },
    });
  },
  me(token: string) {
    return request<User>("/auth/me", { token });
  },
  listProfiles(token: string) {
    return request<{ profiles: Profile[] }>("/profiles", { token });
  },
  createProfile(token: string, name: string) {
    return request<Profile>("/profiles", { method: "POST", token, body: { name } });
  },
  selectProfile(token: string, profileID: string) {
    return request<Profile>(`/profiles/${encodeURIComponent(profileID)}/select`, {
      method: "POST",
      token,
    });
  },
  subscription(token: string) {
    return request<SubscriptionStatus>("/subscriptions/me", { token });
  },
  listSubscriptionPlans() {
    return request<{ plans: SubscriptionPlan[] }>("/subscriptions/plans");
  },
  activateFreePlan(token: string) {
    return request<{ subscription: SubscriptionStatus["subscription"] }>("/subscriptions/subscribe", {
      method: "POST",
      token,
      body: { plan_code: "free" },
    });
  },
  listCollection(token: string, profileID: string, collection: "favorites" | "watchlist") {
    return request<SavedTitlesResponse>(`/profiles/${encodeURIComponent(profileID)}/${collection}`, {
      token,
    });
  },
  addToCollection(token: string, profileID: string, titleID: string, collection: "favorites" | "watchlist") {
    return request<{ title_id: string; added: boolean }>(
      `/profiles/${encodeURIComponent(profileID)}/${collection}`,
      { method: "POST", token, body: { title_id: titleID } },
    );
  },
  removeFromCollection(
    token: string,
    profileID: string,
    titleID: string,
    collection: "favorites" | "watchlist",
  ) {
    return request<{ success: boolean; message: string }>(
      `/profiles/${encodeURIComponent(profileID)}/${collection}/${encodeURIComponent(titleID)}`,
      { method: "DELETE", token },
    );
  },
  startPlayback(token: string, profileID: string, contentType: "movie" | "episode", contentID: string) {
    return request<PlaybackSession>("/playback/sessions", {
      method: "POST",
      token,
      body: { profile_id: profileID, content_type: contentType, content_id: contentID },
    });
  },
  stopPlayback(token: string, sessionID: string) {
    return request<{ success: boolean; message: string }>(
      `/playback/sessions/${encodeURIComponent(sessionID)}`,
      { method: "DELETE", token },
    );
  },
  listAdminTitles(token: string, filters: { q?: string; type?: string; includeArchived?: boolean; page?: number } = {}) {
    return request<AdminTitlePage>(`/admin/catalog/titles${queryString({
      q: filters.q,
      type: filters.type,
      include_archived: filters.includeArchived ? "true" : undefined,
      page: filters.page ?? 1,
      page_size: 30,
    })}`, { token });
  },
  getAdminTitle(token: string, id: string) {
    return request<AdminTitle>(`/admin/catalog/titles/${encodeURIComponent(id)}`, { token });
  },
  createAdminTitle(token: string, body: {
    type: "movie" | "series";
    title: string;
    description: string;
    release_date: string;
    runtime_minutes?: number | null;
    maturity_rating?: string | null;
    video_url?: string | null;
    is_featured?: boolean;
    genre_ids: string[];
    cast: AdminCastInput[];
  }) {
    return request<AdminTitle>("/admin/catalog/titles", { method: "POST", token, body });
  },
  createAdminSubscriptionPlan(token: string, body: {
    code: string;
    name: string;
    description: string;
    duration_days: number;
    can_play: boolean;
  }) {
    return request<{ plan: SubscriptionPlan }>("/admin/subscriptions/plans", { method: "POST", token, body });
  },
  updateAdminTitle(token: string, id: string, body: Record<string, unknown>) {
    return request<AdminTitle>(`/admin/catalog/titles/${encodeURIComponent(id)}`, { method: "PATCH", token, body });
  },
  createAdminGenre(token: string, name: string, slug: string) {
    return request<Genre>("/admin/catalog/genres", { method: "POST", token, body: { name, slug } });
  },
  updateAdminGenre(token: string, id: string, body: { name?: string; slug?: string }) {
    return request<Genre>(`/admin/catalog/genres/${encodeURIComponent(id)}`, { method: "PATCH", token, body });
  },
  deleteAdminGenre(token: string, id: string) {
    return request<{ success: boolean; message: string }>(`/admin/catalog/genres/${encodeURIComponent(id)}`, { method: "DELETE", token });
  },
  listPeople(q = "", page = 1) {
    return request<{ people: Person[]; pagination: PageMetadata }>(`/catalog/people${queryString({ q, page, page_size: 50 })}`);
  },
  createAdminPerson(token: string, name: string, biography: string) {
    return request<Person>("/admin/catalog/people", { method: "POST", token, body: { name, biography } });
  },
  updateAdminPerson(token: string, id: string, body: { name?: string; biography?: string }) {
    return request<Person>(`/admin/catalog/people/${encodeURIComponent(id)}`, { method: "PATCH", token, body });
  },
  deleteAdminPerson(token: string, id: string) {
    return request<{ success: boolean; message: string }>(`/admin/catalog/people/${encodeURIComponent(id)}`, { method: "DELETE", token });
  },
  listAdminSeasons(token: string, titleID: string, includeArchived = false) {
    return request<{ seasons: Season[] }>(`/admin/catalog/titles/${encodeURIComponent(titleID)}/seasons${queryString({ include_archived: includeArchived ? "true" : undefined })}`, { token });
  },
  createAdminSeason(token: string, titleID: string, body: { season_number: number; name: string; release_date?: string | null }) {
    return request<Season>(`/admin/catalog/titles/${encodeURIComponent(titleID)}/seasons`, { method: "POST", token, body });
  },
  updateAdminSeason(token: string, id: string, body: Record<string, unknown>) {
    return request<Season>(`/admin/catalog/seasons/${encodeURIComponent(id)}`, { method: "PATCH", token, body });
  },
  deleteAdminSeason(token: string, id: string) {
    return request<{ success: boolean; message: string }>(`/admin/catalog/seasons/${encodeURIComponent(id)}`, { method: "DELETE", token });
  },
  listAdminEpisodes(token: string, seasonID: string, includeArchived = false) {
    return request<{ episodes: Episode[] }>(`/admin/catalog/seasons/${encodeURIComponent(seasonID)}/episodes${queryString({ include_archived: includeArchived ? "true" : undefined })}`, { token });
  },
  createAdminEpisode(token: string, seasonID: string, body: {
    episode_number: number; title: string; description: string; release_date?: string | null;
    runtime_minutes?: number | null; video_url?: string | null;
  }) {
    return request<Episode>(`/admin/catalog/seasons/${encodeURIComponent(seasonID)}/episodes`, { method: "POST", token, body });
  },
  updateAdminEpisode(token: string, id: string, body: Record<string, unknown>) {
    return request<Episode>(`/admin/catalog/episodes/${encodeURIComponent(id)}`, { method: "PATCH", token, body });
  },
  deleteAdminEpisode(token: string, id: string) {
    return request<{ success: boolean; message: string }>(`/admin/catalog/episodes/${encodeURIComponent(id)}`, { method: "DELETE", token });
  },
  listCatalogImages(ownerType: string, ownerID: string) {
    return request<{ images: CatalogImage[] }>(`/catalog/${encodeURIComponent(ownerType)}/${encodeURIComponent(ownerID)}/images`);
  },
  createAdminImage(token: string, ownerType: string, ownerID: string, body: {
    image_type: string; url: string; alt_text?: string; attribution?: string; source_url?: string;
    license?: string; sort_order?: number; is_primary?: boolean;
  }) {
    return request<CatalogImage>(`/admin/catalog/${encodeURIComponent(ownerType)}/${encodeURIComponent(ownerID)}/images`, { method: "POST", token, body });
  },
  updateAdminImage(token: string, id: string, body: Record<string, unknown>) {
    return request<CatalogImage>(`/admin/catalog/images/${encodeURIComponent(id)}`, { method: "PATCH", token, body });
  },
  deleteAdminImage(token: string, id: string) {
    return request<{ success: boolean; message: string }>(`/admin/catalog/images/${encodeURIComponent(id)}`, { method: "DELETE", token });
  },
};