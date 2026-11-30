import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { coverUrl, isSearchable, searchBooks } from "./openlibrary";

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
	vi.stubGlobal("fetch", fetchMock);
});

afterEach(() => {
	vi.unstubAllGlobals();
	fetchMock.mockReset();
});

describe("searchBooks", () => {
	it("asks Open Library for the fields it needs", async () => {
		fetchMock.mockResolvedValue(Response.json({ docs: [] }));
		const controller = new AbortController();

		await searchBooks("goodnight moon & co", controller.signal);

		const [url, init] = fetchMock.mock.calls[0];
		const params = new URL(String(url)).searchParams;
		expect(String(url)).toMatch(/^https:\/\/openlibrary\.org\/search\.json\?/);
		expect(params.get("q")).toBe("goodnight moon & co");
		expect(params.get("fields")).toBe(
			"key,title,author_name,cover_i,first_publish_year",
		);
		expect(params.get("limit")).toBe("20");
		expect(init?.signal).toBe(controller.signal);
	});

	it("turns works into search results", async () => {
		fetchMock.mockResolvedValue(
			Response.json({
				docs: [
					{
						key: "/works/OL151798W",
						title: "Goodnight Moon",
						author_name: ["Margaret Wise Brown"],
						cover_i: 35556,
						first_publish_year: 1947,
					},
					{ key: "/works/OL20877447W", title: "Pat the Bunny", cover_i: -1 },
				],
			}),
		);

		await expect(searchBooks("bedtime")).resolves.toEqual([
			{
				workId: "OL151798W",
				title: "Goodnight Moon",
				authors: ["Margaret Wise Brown"],
				coverUrl: "https://covers.openlibrary.org/b/id/35556-M.jpg",
				firstPublishYear: 1947,
			},
			{
				workId: "OL20877447W",
				title: "Pat the Bunny",
				authors: [],
				coverUrl: undefined,
				firstPublishYear: undefined,
			},
		]);
	});

	it("throws when Open Library fails", async () => {
		fetchMock.mockResolvedValue(new Response("down", { status: 503 }));

		await expect(searchBooks("gruffalo")).rejects.toMatchObject({
			status: 503,
			message: "Open Library search failed (503)",
		});
	});
});

describe("isSearchable", () => {
	it.each([
		["", false],
		["g", false],
		["go", true],
		["9780064430173", true],
	])("treats %j as searchable: %s", (query, searchable) => {
		expect(isSearchable(query)).toBe(searchable);
	});
});

describe("coverUrl", () => {
	it("builds a medium cover URL", () => {
		expect(coverUrl(35556)).toBe(
			"https://covers.openlibrary.org/b/id/35556-M.jpg",
		);
	});
});
