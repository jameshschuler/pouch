import { describe, expect, it } from "vitest";
import { formatItemCount, isListType } from "./lists";

describe("formatItemCount", () => {
	it.each([
		[0, "0 items"],
		[1, "1 item"],
		[2, "2 items"],
		[120, "120 items"],
	])("formats %i as %s", (count, text) => {
		expect(formatItemCount(count)).toBe(text);
	});
});

describe("isListType", () => {
	it.each([
		["books", true],
		["anything", true],
		["collection", false],
		["", false],
		[undefined, false],
	])("treats %j as a list type: %s", (value, want) => {
		expect(isListType(value)).toBe(want);
	});
});
