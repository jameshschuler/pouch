import { describe, expect, it } from "vitest";
import { formatAuthors } from "./books";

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
