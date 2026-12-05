import { describe, expect, it } from "vitest";
import type { Item } from "#/types/api";
import {
	csvFileName,
	guessListType,
	importItems,
	itemsToCsv,
	readImportCsv,
} from "./transfer";

const book: Item = {
	id: "item-1",
	source: "openlibrary",
	workId: "OL151798W",
	title: "Goodnight Moon",
	authors: ["Margaret Wise Brown", "Clement Hurd"],
	publishedYear: 1947,
	isbn: "9780064430173",
	imageUrl: "https://covers.openlibrary.org/b/id/35556-M.jpg",
	url: null,
	store: null,
	priceCents: null,
	currency: null,
	previewPending: false,
	pinnedAt: null,
	notes: "Board book, please",
	boughtAt: "2026-11-29T10:00:00Z",
	addedBy: null,
	addedByYou: true,
	createdAt: "2026-11-28T09:30:00Z",
};

describe("itemsToCsv and readImportCsv", () => {
	it("round-trips a book", () => {
		const rows = readImportCsv(itemsToCsv([book]));

		expect(rows).toEqual([
			{
				title: "Goodnight Moon",
				authors: ["Margaret Wise Brown", "Clement Hurd"],
				year: 1947,
				isbn: "9780064430173",
				link: "",
				note: "Board book, please",
				workId: "OL151798W",
				coverId: 35556,
			},
		]);
	});

	it("writes a header and marks purchased items", () => {
		const [header, row] = itemsToCsv([book]).split("\r\n");

		expect(header).toBe(
			"Title,Authors,Year,ISBN,Link,Note,Purchased,Open Library work,Cover",
		);
		expect(row).toContain(",Yes,OL151798W,");
	});
});

describe("formula-looking titles", () => {
	it("round-trips without running as a formula", () => {
		const csv = itemsToCsv([{ ...book, title: "=1+1" }]);

		expect(csv).toContain("'=1+1");
		expect(readImportCsv(csv)[0].title).toBe("=1+1");
	});
});

describe("readImportCsv", () => {
	it("reads a hand-made sheet with only some columns, in any order", () => {
		const rows = readImportCsv(
			"note,title,link\nAny color,Stacking rings,https://example.com/rings\n,,\n",
		);

		expect(rows).toEqual([
			{
				title: "Stacking rings",
				authors: [],
				year: undefined,
				isbn: "",
				link: "https://example.com/rings",
				note: "Any color",
				workId: "",
				coverId: undefined,
			},
		]);
	});

	it.each([
		["an empty file", "", "This file is empty."],
		[
			"a file without a Title column",
			"Name,Link\nRings,",
			"The file needs a Title column.",
		],
	])("rejects %s", (_name, text, message) => {
		expect(() => readImportCsv(text)).toThrow(message);
	});
});

describe("guessListType", () => {
	it("guesses books when rows have book details", () => {
		expect(guessListType(readImportCsv(itemsToCsv([book])))).toBe("books");
	});

	it("guesses anything otherwise", () => {
		expect(
			guessListType(readImportCsv("Title,Link\nRings,https://x.com")),
		).toBe("anything");
	});
});

describe("importItems", () => {
	const rows = readImportCsv(
		itemsToCsv([
			book,
			{ ...book, workId: null, title: "Lullabies", imageUrl: null },
		]),
	);

	it("sends book details to a Books list", () => {
		expect(importItems(rows, "books")).toEqual([
			{
				title: "Goodnight Moon",
				workId: "OL151798W",
				authors: ["Margaret Wise Brown", "Clement Hurd"],
				publishedYear: 1947,
				isbn: "9780064430173",
				coverId: 35556,
				notes: "Board book, please",
			},
			{
				title: "Lullabies",
				workId: undefined,
				authors: ["Margaret Wise Brown", "Clement Hurd"],
				publishedYear: 1947,
				isbn: "9780064430173",
				coverId: undefined,
				notes: "Board book, please",
			},
		]);
	});

	it("sends only the title, link and note to an Anything list", () => {
		expect(importItems(rows, "anything")[0]).toEqual({
			title: "Goodnight Moon",
			url: undefined,
			notes: "Board book, please",
		});
	});
});

describe("csvFileName", () => {
	it.each([
		["Bedtime books for Ada", "bedtime-books-for-ada.csv"],
		["Ada's 1st birthday!", "ada-s-1st-birthday.csv"],
		["🎂", "list.csv"],
	])("names %s as %s", (title, name) => {
		expect(csvFileName(title)).toBe(name);
	});
});
