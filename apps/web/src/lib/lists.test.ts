import { describe, expect, it } from "vitest";
import type { Item } from "#/types/api";
import {
	canRemoveItem,
	formatItemCount,
	formatListTimes,
	isListType,
	isWebLink,
	linkHost,
	nameFromLink,
	splitBought,
} from "./lists";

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

describe("formatListTimes", () => {
	const now = new Date("2026-12-01T12:00:00Z");

	it("shows both times when the list changed later", () => {
		expect(
			formatListTimes("2026-11-30T09:00:00Z", "2026-12-01T10:00:00Z", now),
		).toBe("Created yesterday · Updated 2 hours ago");
	});

	it("shows only the created time when both read the same", () => {
		expect(
			formatListTimes("2026-12-01T11:58:30Z", "2026-12-01T11:58:50Z", now),
		).toBe("Created 1 minute ago");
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

describe("nameFromLink", () => {
	it.each([
		[
			"https://kinderplanetcompany.com/products/wash-your-little-paws-cat-print",
			"Wash your little paws cat print",
		],
		[
			"https://www.amazon.com/Fisher-Price-Rock-Glow-Sonic/dp/B07XLRZJ2P?th=1",
			"Fisher price rock glow sonic",
		],
		[
			"https://www.etsy.com/listing/1234567/handmade_wooden_stacking_rings",
			"Handmade wooden stacking rings",
		],
		[
			"https://www.target.com/p/wooden-stacking-rings/-/A-12345678",
			"Wooden stacking rings",
		],
		[
			"https://shop.example.com/toys/soft%20bunny%20rattle.html",
			"Soft bunny rattle",
		],
		["https://example.com/p/-wooden-stacking-rings-", "Wooden stacking rings"],
		["https://example.com/", ""],
		["https://example.com/products/12345", ""],
		["https://example.com/p/A-12345", ""],
		["https://example.com/bad%E0%A4%A", ""],
	])("reads %s as %j", (link, name) => {
		expect(nameFromLink(link)).toBe(name);
	});
});

describe("splitBought", () => {
	const item = (id: string, boughtAt: string | null): Item => ({
		id,
		source: "manual",
		workId: null,
		title: id,
		authors: [],
		publishedYear: null,
		isbn: null,
		imageUrl: null,
		url: null,
		notes: null,
		boughtAt,
		addedByYou: false,
		createdAt: "2026-11-28T09:30:00Z",
	});

	it("keeps the order within each group", () => {
		const { toBuy, bought } = splitBought([
			item("rings", null),
			item("rattle", "2026-11-29T10:00:00Z"),
			item("blocks", null),
			item("towel", "2026-11-29T11:00:00Z"),
		]);

		expect(toBuy.map((i) => i.id)).toEqual(["rings", "blocks"]);
		expect(bought.map((i) => i.id)).toEqual(["rattle", "towel"]);
	});

	it("handles an empty list", () => {
		expect(splitBought([])).toEqual({ toBuy: [], bought: [] });
	});
});

describe("canRemoveItem", () => {
	const item = (addedByYou: boolean): Item => ({
		id: "item-1",
		source: "manual",
		workId: null,
		title: "Wooden stacking rings",
		authors: [],
		publishedYear: null,
		isbn: null,
		imageUrl: null,
		url: null,
		notes: null,
		boughtAt: null,
		addedByYou,
		createdAt: "2026-11-28T09:30:00Z",
	});

	it.each([
		["owner", false, true],
		["owner", true, true],
		["editor", true, true],
		["editor", false, false],
	] as const)("lets an %s remove an item they added: %s → %s", (role, addedByYou, want) => {
		expect(canRemoveItem(role, item(addedByYou))).toBe(want);
	});
});
