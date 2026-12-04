import { describe, expect, it } from "vitest";
import type { Item } from "#/types/api";
import {
	canChangeItem,
	formatItemCount,
	formatListTimes,
	groupByStore,
	isListType,
	isWebLink,
	nameFromLink,
	parseAuthors,
	replaceItem,
	splitBought,
	submitLabel,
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
			"https://www.amazon.com/Logitech-Lightweight-Wireless-Gaming-Headset/dp/B08KY2WFGP/ref=pd_sbs_d_sccl_2_4/131-0902444-8051408?pd_rd_w=4MURz&psc=1",
			"Logitech lightweight wireless gaming headset",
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
		store: null,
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

describe("groupByStore", () => {
	const item = (id: string, store: string | null): Item => ({
		id,
		source: "manual",
		workId: null,
		title: id,
		authors: [],
		publishedYear: null,
		isbn: null,
		imageUrl: null,
		url: store && "https://example.com",
		store,
		notes: null,
		boughtAt: null,
		addedByYou: false,
		createdAt: "2026-11-28T09:30:00Z",
	});
	const summary = (items: Item[]) =>
		groupByStore(items).map((group) => [
			group.store,
			group.items.map((i) => i.id),
		]);

	it("groups by store in name order, keeping item order, with no store last", () => {
		expect(
			summary([
				item("shorts", "raskolapparel.com"),
				item("blanket", null),
				item("headset", "Amazon"),
				item("pants", "raskolapparel.com"),
				item("excavator", "Amazon"),
			]),
		).toEqual([
			["Amazon", ["headset", "excavator"]],
			["raskolapparel.com", ["shorts", "pants"]],
			[null, ["blanket"]],
		]);
	});

	it("handles an empty list", () => {
		expect(groupByStore([])).toEqual([]);
	});
});

describe("parseAuthors", () => {
	it.each([
		["Margaret Wise Brown", ["Margaret Wise Brown"]],
		[
			"Margaret Wise Brown, Clement Hurd",
			["Margaret Wise Brown", "Clement Hurd"],
		],
		[" Eric Carle ,, ", ["Eric Carle"]],
		["", []],
	])("reads %j as %j", (text, authors) => {
		expect(parseAuthors(text)).toEqual(authors);
	});
});

describe("replaceItem", () => {
	const item = (id: string, title: string): Item => ({
		id,
		source: "manual",
		workId: null,
		title,
		authors: [],
		publishedYear: null,
		isbn: null,
		imageUrl: null,
		url: null,
		store: null,
		notes: null,
		boughtAt: null,
		addedByYou: false,
		createdAt: "2026-11-28T09:30:00Z",
	});

	it("swaps in the updated item and keeps the rest", () => {
		const list = {
			title: "Birthday",
			items: [item("a", "Rings"), item("b", "Blocks")],
		};

		expect(replaceItem(list, item("b", "Wooden blocks"))).toEqual({
			title: "Birthday",
			items: [item("a", "Rings"), item("b", "Wooden blocks")],
		});
	});
});

describe("submitLabel", () => {
	it.each([
		[false, false, "Add book"],
		[false, true, "Adding…"],
		[true, false, "Save"],
		[true, true, "Saving…"],
	])("editing %s, pending %s → %s", (editing, pending, label) => {
		expect(submitLabel(editing, pending, "Add book")).toBe(label);
	});
});

describe("canChangeItem", () => {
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
		store: null,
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
	] as const)("lets an %s change an item they added: %s → %s", (role, addedByYou, want) => {
		expect(canChangeItem(role, item(addedByYou))).toBe(want);
	});
});
