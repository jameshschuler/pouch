import { describe, expect, it } from "vitest";
import { parseCsv, toCsv, unescapeFormula } from "./csv";

describe("toCsv", () => {
	it("quotes fields with commas, quotes and line breaks", () => {
		expect(
			toCsv([
				["Title", "Note"],
				["Goodnight Moon", 'Says "goodnight", twice'],
				["Rings", "Line one\nline two"],
			]),
		).toBe(
			'Title,Note\r\nGoodnight Moon,"Says ""goodnight"", twice"\r\nRings,"Line one\nline two"',
		);
	});
});

describe("formula escaping", () => {
	it.each([
		['=HYPERLINK("x")', '\'=HYPERLINK(""x"")'],
		["+1 rattle", "'+1 rattle"],
		["-note", "'-note"],
		["@mention", "'@mention"],
		["Goodnight Moon", "Goodnight Moon"],
	])("writes %s safely", (value, written) => {
		const cell = toCsv([[value]]);
		expect(cell.replace(/^"|"$/g, "")).toBe(written);
		expect(unescapeFormula(parseCsv(cell)[0][0])).toBe(value);
	});

	it("leaves a real leading apostrophe alone", () => {
		expect(unescapeFormula("'90s songs")).toBe("'90s songs");
	});
});

describe("parseCsv", () => {
	it("reads what toCsv writes", () => {
		const rows = [
			["Title", "Note"],
			["Goodnight Moon", 'Says "goodnight", twice'],
			["Rings", "Line one\nline two"],
			["Empty note", ""],
		];

		expect(parseCsv(toCsv(rows))).toEqual(rows);
	});

	it.each([
		[
			"Unix line endings",
			"a,b\n1,2\n",
			[
				["a", "b"],
				["1", "2"],
			],
		],
		[
			"no trailing newline",
			"a,b\r\n1,2",
			[
				["a", "b"],
				["1", "2"],
			],
		],
		[
			"blank lines",
			"a,b\n\n1,2\n\n",
			[
				["a", "b"],
				["1", "2"],
			],
		],
		["empty file", "", []],
	])("handles %s", (_name, text, rows) => {
		expect(parseCsv(text)).toEqual(rows);
	});
});
