import { expect, test, type Page, type Route } from "@playwright/test";

const movieID = "11111111-1111-4111-8111-111111111111";
const personID = "99999999-9999-4999-8999-999999999999";
const profileID = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa";
const sessionID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb";
const createdAt = "2026-10-12T10:00:00Z";
const genre = { id: "cccccccc-cccc-4ccc-8ccc-cccccccccccc", name: "Drama", slug: "drama" };

const movie = {
  id: movieID,
  type: "movie",
  title: "Arrival",
  description: "A linguist searches for a way to communicate with visitors from beyond Earth.",
  release_date: "2016-11-11",
  runtime_minutes: 116,
  maturity_rating: "PG-13",
  poster_url: "",
  backdrop_url: "",
  is_featured: true,
  genres: [genre],
  cast: [{ person_id: personID, name: "Tom Cruise", role: "actor", character_name: "Maverick", billing_order: 1 }],
};

const seriesCredit = {
  id: "22222222-2222-4222-8222-222222222222",
  type: "series",
  title: "The Example Series",
  description: "A sample series credit.",
  release_date: "2020-01-01",
  poster_url: "",
};

const person = {
  id: personID,
  name: "Tom Cruise",
  biography: "An actor and producer.",
  profile_image_url: "",
  credits: [
    { title: { ...movie, cast: [] }, role: "actor", character_name: "Maverick" },
    { title: seriesCredit, role: "producer" },
  ],
};

const profile = {
  id: profileID,
  name: "Alex",
  created_at: createdAt,
  updated_at: createdAt,
};

const subscription = {
  id: "dddddddd-dddd-4ddd-8ddd-dddddddddddd",
  status: "active",
  ends_at: "2027-01-01T00:00:00Z",
  plan: { code: "free", name: "Free Demo" },
};

async function mockAPI(page: Page) {
  const recentQueries: string[] = [];
  const stoppedSessions: string[] = [];

  await page.route("**/api/v1/**", async (route: Route) => {
    const request = route.request();
    const url = new URL(request.url());
    const path = url.pathname.replace(/^\/api\/v1/, "");
    const method = request.method();
    const json = (body: unknown, status = 200) => route.fulfill({
      status,
      contentType: "application/json",
      body: JSON.stringify(body),
    });

    if (path === "/catalog/featured" && method === "GET") return json({ titles: [movie] });
    if (path === "/catalog/genres" && method === "GET") return json({ genres: [genre] });
    if (path === "/catalog/titles" && method === "GET") {
      if (url.searchParams.get("sort") === "created_at") recentQueries.push(url.search);
      return json({ titles: [movie], pagination: { page: 1, page_size: 9, total_count: 1, total_pages: 1 } });
    }
    if (path === `/catalog/titles/${movieID}` && method === "GET") return json(movie);
    if (path === `/catalog/people/${personID}` && method === "GET") return json(person);
    if (path === `/catalog/titles/${movieID}/reviews` && method === "GET") {
      return json({ average_rating: 0, review_count: 0, reviews: [], pagination: { page: 1, page_size: 10, total_count: 0, total_pages: 1 } });
    }
    if (path === "/auth/login" && method === "POST") {
      return json({ access_token: "test-access-token", token_type: "Bearer", expires_at: "2027-01-01T00:00:00Z", user: {
        id: "eeeeeeee-eeee-4eee-8eee-eeeeeeeeeeee",
        email: "viewer@example.com",
        role: "user",
        created_at: createdAt,
        updated_at: createdAt,
      } });
    }
    if (path === "/subscriptions/me" && method === "GET") return json({ has_playback_access: false, subscription: null });
    if (path === "/subscriptions/subscribe" && method === "POST") return json({ subscription });
    if (path === "/profiles" && method === "GET") return json({ profiles: [profile] });
    if (path === `/profiles/${profileID}/select` && method === "POST") return json(profile);
    if (path === `/profiles/${profileID}/favorites` && method === "GET") return json({ titles: [] });
    if (path === `/profiles/${profileID}/watchlist` && method === "GET") return json({ titles: [] });
    if (path === "/playback/sessions" && method === "POST") return json({
      id: sessionID,
      profile_id: profileID,
      content_type: "movie",
      content_id: movieID,
      stream_url: "https://media.example.test/sample/master.m3u8",
      started_at: createdAt,
    }, 201);
    if (path === `/playback/sessions/${sessionID}` && method === "DELETE") {
      stoppedSessions.push(sessionID);
      return json({ success: true, message: "Playback session stopped successfully" });
    }

    return json({ error: `Unexpected test API request: ${method} ${path}` }, 404);
  });

  await page.route("https://media.example.test/**", (route) => route.fulfill({ status: 404, body: "not found" }));
  return { recentQueries, stoppedSessions };
}

test("recently added shelf opens the complete newest-first catalog", async ({ page }) => {
  const { recentQueries } = await mockAPI(page);
  await page.goto("/");

  await expect(page.getByRole("heading", { name: "Recently added" })).toBeVisible();
  await expect(page.getByRole("button", { name: /See all recent titles/ })).toBeVisible();
  await page.getByRole("button", { name: /See all recent titles/ }).click();

  await expect(page.getByRole("heading", { name: "Recently added" })).toBeVisible();
  await expect(page.getByRole("button", { name: "View Arrival" })).toBeVisible();
  await expect.poll(() => recentQueries.some((query) => query.includes("sort=created_at") && query.includes("page_size=9"))).toBe(true);
});

test("guest can browse, then sign in and start a profile-authorized demo stream", async ({ page }) => {
  const { stoppedSessions } = await mockAPI(page);
  await page.goto("/");

  await page.getByRole("button", { name: "More details" }).click();
  await expect(page.getByRole("heading", { name: "Arrival", level: 1 })).toBeVisible();
  await page.getByRole("tab", { name: "Reviews" }).click();
  await expect(page.getByText("Be the first to share a thought.")).toBeVisible();
  await page.getByRole("tab", { name: "Details" }).click();
  await page.getByRole("button", { name: "Play film" }).click();

  await expect(page.getByRole("dialog", { name: "Your next story is waiting." })).toBeVisible();
  await page.getByLabel("Email address").fill("viewer@example.com");
  await page.getByLabel("Password").fill("CinemaPass123!");
  await page.getByRole("dialog", { name: "Your next story is waiting." }).getByRole("button", { name: "Sign in" }).click();

  await page.getByRole("button", { name: /Activate free pass/ }).click();
  await expect(page.getByRole("heading", { name: "Choose a profile" })).toBeVisible();
  await page.getByRole("button", { name: /Alex/ }).click();
  await expect(page.getByRole("dialog", { name: "Playing Arrival" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Enter full screen" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Retry stream" })).toBeVisible();
  await page.getByRole("button", { name: "Enter full screen" }).click();
  await expect(page.getByRole("button", { name: "Exit full screen" })).toBeVisible();
  await page.getByRole("button", { name: "Exit full screen" }).click();

  await page.getByRole("button", { name: "Stop playback" }).first().click();
  await expect(page.getByRole("dialog", { name: "Playing Arrival" })).toHaveCount(0);
  expect(stoppedSessions).toEqual([sessionID]);
});

test("cast names open a person page with movie and series credits", async ({ page }) => {
  await mockAPI(page);
  await page.goto("/");
  await page.getByRole("button", { name: "More details" }).click();
  await page.getByRole("button", { name: "View Tom Cruise profile" }).click();

  await expect(page.getByRole("heading", { name: "Tom Cruise", level: 1 })).toBeVisible();
  await expect(page.getByRole("article", { name: "Tom Cruise filmography" })).toBeVisible();
  await expect(page.getByRole("button", { name: /Arrival.*Movie.*actor/ })).toBeVisible();
  await expect(page.getByRole("button", { name: /The Example Series.*Series.*producer/ })).toBeVisible();
  await page.getByRole("button", { name: "Back to title" }).click();
  await expect(page.getByRole("heading", { name: "Arrival", level: 1 })).toBeVisible();
});