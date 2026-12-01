import { describe, expect, it } from "vitest";
import { bookItem, formatAuthors } from "./books";

describe("formatAuthors", () => {
	it.each([
		[[], ""],
		[["Margaret Wise Brown"], "Margaret Wise Brown"],
		[["Eric Carle", "Eric Carle"], "Eric Carle"],
		[["Bill Martin Jr.", "Eric Carle"], "Bill Martin Jr. and Eric Carle"],
		[
			["Julia Donaldson", "Axel Scheffler", "Lydia Monks"],
			"Julia Donaldson, Axel Scheffler and 1 more",
		],
		[
			["A. A. Milne", "E. H. Shepard", "Ernest Shepard", "Stephen Slesinger"],
			"A. A. Milne, E. H. Shepard and 2 more",
		],
	])("formats %j as %s", (authors, text) => {
		expect(formatAuthors(authors)).toBe(text);
	});
});

describe("bookItem", () => {
	it("turns a search result into a new list item", () => {
		expect(
			bookItem({
				workId: "OL151798W",
				title: "Goodnight Moon",
				authors: ["Margaret Wise Brown"],
				coverId: 35556,
				coverUrl: "https://covers.openlibrary.org/b/id/35556-M.jpg",
				firstPublishYear: 1947,
				isbn: "9780694003617",
			}),
		).toEqual({
			title: "Goodnight Moon",
			workId: "OL151798W",
			authors: ["Margaret Wise Brown"],
			publishedYear: 1947,
			isbn: "9780694003617",
			coverId: 35556,
		});
	});
});
