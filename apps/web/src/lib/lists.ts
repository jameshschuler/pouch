import type { Item, ListSummary, ListType, MemberRole } from "#/types/api";
import { type Recency, recency } from "./dates";

export const maxListTitleLength = 100;

export function formatItemCount(count: number): string {
	return count === 1 ? "1 item" : `${count} items`;
}

export const listTypeValues = [
	"books",
	"anything",
] as const satisfies readonly ListType[];

export function isListType(value: unknown): value is ListType {
	return listTypeValues.some((type) => type === value);
}

export function isWebLink(value: string): boolean {
	try {
		const { protocol, hostname } = new URL(value);
		return (protocol === "http:" || protocol === "https:") && hostname !== "";
	} catch {
		return false;
	}
}

const minWordLetters = 3;

export function nameFromLink(link: string): string {
	const segments = new URL(link).pathname.split("/").map(decodeSegment);
	const words = segments
		.reverse()
		.filter((segment) => !segment.includes("="))
		.map((segment) =>
			segment
				.replace(/\.[a-z0-9]+$/i, "")
				.split(/[-_+\s]+/)
				.filter(Boolean),
		)
		.find(looksLikeName);
	if (!words) {
		return "";
	}
	const name = words.join(" ").toLowerCase();
	return name.charAt(0).toUpperCase() + name.slice(1);
}

function decodeSegment(segment: string): string {
	try {
		return decodeURIComponent(segment);
	} catch {
		return segment;
	}
}

function looksLikeName(words: string[]): boolean {
	const named = words.filter((word) => /\p{L}/u.test(word));
	return (
		named.length >= 2 &&
		named.some((word) => word.replace(/\P{L}/gu, "").length >= minWordLetters)
	);
}

export interface RecencyGroup {
	label: Recency;
	lists: ListSummary[];
}

export function groupByRecency(
	lists: ListSummary[],
	now: Date,
): RecencyGroup[] {
	const groups: RecencyGroup[] = [];
	for (const list of lists) {
		const label = recency(list.updatedAt, now);
		const group = groups.find((g) => g.label === label);
		if (group) {
			group.lists.push(list);
		} else {
			groups.push({ label, lists: [list] });
		}
	}
	return groups;
}

export function splitPinned(items: Item[]): {
	pinned: Item[];
	rest: Item[];
} {
	return {
		pinned: items
			.filter((item) => item.pinnedAt !== null)
			.sort((a, b) => (a.pinnedAt ?? "").localeCompare(b.pinnedAt ?? "")),
		rest: items.filter((item) => item.pinnedAt === null),
	};
}

export function splitBought(items: Item[]): { toBuy: Item[]; bought: Item[] } {
	return {
		toBuy: items.filter((item) => item.boughtAt === null),
		bought: items.filter((item) => item.boughtAt !== null),
	};
}

export interface StoreGroup {
	store: string | null;
	items: Item[];
}

export function groupByStore(items: Item[]): StoreGroup[] {
	const groups = new Map<string | null, Item[]>();
	for (const item of items) {
		const group = groups.get(item.store);
		if (group) {
			group.push(item);
		} else {
			groups.set(item.store, [item]);
		}
	}
	return [...groups]
		.map(([store, grouped]) => ({ store, items: grouped }))
		.sort((a, b) => {
			if (a.store === null || b.store === null) {
				return a.store === null ? 1 : -1;
			}
			return a.store.localeCompare(b.store, undefined, { sensitivity: "base" });
		});
}

export const previewCheckMs = 3000;
export const previewWaitMs = 30_000;

export function replaceItem<T extends { items: Item[] }>(
	list: T,
	updated: Item,
): T {
	return {
		...list,
		items: list.items.map((item) => (item.id === updated.id ? updated : item)),
	};
}

export function parseAuthors(text: string): string[] {
	return text
		.split(",")
		.map((name) => name.trim())
		.filter(Boolean);
}

export function submitLabel(
	editing: boolean,
	pending: boolean,
	addLabel: string,
): string {
	if (editing) {
		return pending ? "Saving…" : "Save";
	}
	return pending ? "Adding…" : addLabel;
}

export function canChangeItem(role: MemberRole, item: Item): boolean {
	return role === "owner" || item.addedByYou;
}
