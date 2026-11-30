import { describe, expect, it } from "vitest";
import { formatItemCount, isListType, isWebLink, linkHost } from "./lists";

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

describe("linkHost", () => {
	it.each([
		["https://www.example.com/rings?ref=1", "example.com"],
		["http://shop.example.co.uk/toys", "shop.example.co.uk"],
		["https://example.com", "example.com"],
	])("shows %s as %s", (url, host) => {
		expect(linkHost(url)).toBe(host);
	});
});

describe("isWebLink", () => {
	it.each([
		["https://example.com/rings", true],
		["http://localhost:3000", true],
		["example.com/rings", false],
		["https://", false],
		["javascript:alert(1)", false],
		["", false],
	])("treats %j as a web link: %s", (value, want) => {
		expect(isWebLink(value)).toBe(want);
	});
});
