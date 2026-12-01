import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import {
	coverUrl,
	isSearchable,
	pickIsbn,
	SearchTimeoutError,
	searchBooks,
} from "./openlibrary";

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
			"key,title,author_name,cover_i,first_publish_year,isbn",
		);
		expect(params.get("limit")).toBe("20");
		controller.abort();
		expect(init?.signal?.aborted).toBe(true);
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
						isbn: ["0694003611", "9780694003617", "9780060775858"],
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
				coverId: 35556,
				coverUrl: "https://covers.openlibrary.org/b/id/35556-M.jpg",
				firstPublishYear: 1947,
				isbn: "9780694003617",
			},
			{
				workId: "OL20877447W",
				title: "Pat the Bunny",
				authors: [],
				coverId: undefined,
				coverUrl: undefined,
				firstPublishYear: undefined,
				isbn: undefined,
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

describe("searchBooks timeout", () => {
	afterEach(() => {
		vi.useRealTimers();
	});

	function hangUntilAborted() {
		fetchMock.mockImplementation(
			(_url, init) =>
				new Promise((_resolve, reject) => {
					init?.signal?.addEventListener("abort", () =>
						reject(new DOMException("aborted", "AbortError")),
					);
				}),
		);
	}

	it("gives up after 10 seconds", async () => {
		vi.useFakeTimers();
		hangUntilAborted();

		const search = searchBooks("gruffalo");
		const settled = expect(search).rejects.toBeInstanceOf(SearchTimeoutError);
		await vi.advanceTimersByTimeAsync(9_999);
		expect(vi.getTimerCount()).toBe(1);
		await vi.advanceTimersByTimeAsync(1);

		await settled;
		await expect(search).rejects.toThrow("it took longer than 10 seconds");
	});

	it("stops when the caller cancels, without calling it a timeout", async () => {
		hangUntilAborted();
		const controller = new AbortController();

		const search = searchBooks("gruffalo", controller.signal);
		controller.abort();

		await expect(search).rejects.toMatchObject({ name: "AbortError" });
	});

	it("clears its timer once Open Library answers", async () => {
		vi.useFakeTimers();
		fetchMock.mockResolvedValue(Response.json({ docs: [] }));

		await searchBooks("gruffalo");

		expect(vi.getTimerCount()).toBe(0);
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

describe("pickIsbn", () => {
	it.each([
		[["0694003611", "9780694003617"], "9780694003617"],
		[["0694003611", "080442957X"], "0694003611"],
		[["B000ABCDEF", "9790000000001"], "9790000000001"],
		[["9780064430174", "9780064430173"], "9780064430173"],
		[["0064430171", "080442957X"], "080442957X"],
		[["12345"], undefined],
		[[], undefined],
	])("picks from %j: %s", (isbns, want) => {
		expect(pickIsbn(isbns)).toBe(want);
	});
});
