import { describe, expect, it } from "vitest";
import type { Item, Member, MemberRole } from "#/types/api";
import { addedByName, canRemoveMember, needsName, tidyName } from "./members";

describe("members", () => {
	const you: Member = { userId: "u1", name: null, role: "owner", you: true };
	const sam: Member = { userId: "u2", name: "Sam", role: "editor", you: false };
	const item = (addedBy: string | null, addedByYou = false): Item => ({
		id: "item-1",
		source: "manual",
		workId: null,
		title: "Play silks",
		authors: [],
		publishedYear: null,
		isbn: null,
		imageUrl: null,
		url: null,
		store: null,
		priceCents: null,
		currency: null,
		previewPending: false,
		pinnedAt: null,
		notes: null,
		boughtAt: null,
		addedBy,
		addedByYou,
		createdAt: "2026-11-28T09:30:00Z",
	});

	const names = { u1: "Jamie", u2: "Sam", u4: "Alex" };

	it.each([
		["another member", item("u2"), "Sam"],
		["someone who was removed", item("u4"), "Alex"],
		["someone without a name", item("u3"), null],
		["you", item("u1", true), null],
		["nobody", item(null), null],
	])("names %s", (_, added, want) => {
		expect(addedByName(added, names)).toBe(want);
	});

	it.each([
		["you alone", [you], false],
		["shared, no name", [you, sam], true],
		["shared, named", [{ ...you, name: "Jamie" }, sam], false],
		["no members", [], false],
	])("asks for a name: %s", (_, members, want) => {
		expect(needsName(members)).toBe(want);
	});
});

describe("tidyName", () => {
	it.each([
		["Sam", "Sam"],
		["  Sam Lee ", "Sam Lee"],
		["Sam  \n Lee", "Sam Lee"],
		["   ", ""],
	])("tidies %j to %j", (text, want) => {
		expect(tidyName(text)).toBe(want);
	});
});

describe("canRemoveMember", () => {
	const member = (role: MemberRole, you = false): Member => ({
		userId: "u2",
		name: "Sam",
		role,
		you,
	});

	it.each<[string, MemberRole, Member, boolean]>([
		["owner removes a collaborator", "owner", member("editor"), true],
		["owner can't remove another owner", "owner", member("owner"), false],
		["owner can't remove themselves", "owner", member("owner", true), false],
		["collaborator can't remove anyone", "editor", member("editor"), false],
	])("%s", (_, viewer, target, want) => {
		expect(canRemoveMember(viewer, target)).toBe(want);
	});
});
