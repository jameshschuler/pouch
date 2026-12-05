import { describe, expect, it } from "vitest";
import type { Item, SharedList } from "#/types/api";
import { shareLinkUrl, shareMeta } from "./share";

const item: Item = {
	id: "item-1",
	source: "openlibrary",
	workId: "OL151798W",
	title: "Goodnight Moon",
	authors: ["Margaret Wise Brown"],
	publishedYear: 1947,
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
	addedBy: null,
	addedByYou: false,
	createdAt: "2026-11-28T09:30:00Z",
};

describe("shareLinkUrl", () => {
	it("builds the share link on the given origin", () => {
		expect(shareLinkUrl("https://pouch.app", "k3x9QaB2cD")).toBe(
			"https://pouch.app/l/k3x9QaB2cD",
		);
	});
});

describe("shareMeta", () => {
	it("describes the list for chat app previews", () => {
		const list: SharedList = {
			title: "Bedtime books",
			type: "books",
			items: [
				item,
				{
					...item,
					id: "item-2",
					imageUrl: "https://covers.openlibrary.org/b/id/35556-M.jpg",
				},
			],
		};

		expect(shareMeta(list)).toEqual([
			{ title: "Bedtime books · Pouch" },
			{ name: "description", content: "2 items on Pouch" },
			{ property: "og:title", content: "Bedtime books" },
			{ property: "og:description", content: "2 items on Pouch" },
			{ property: "og:type", content: "website" },
			{
				property: "og:image",
				content: "https://covers.openlibrary.org/b/id/35556-M.jpg",
			},
			{ name: "twitter:card", content: "summary_large_image" },
		]);
	});

	it("leaves out the image when no item has one", () => {
		const meta = shareMeta({ title: "Birthday", type: "anything", items: [] });

		expect(meta).not.toContainEqual(
			expect.objectContaining({ property: "og:image" }),
		);
		expect(meta).toContainEqual({ name: "twitter:card", content: "summary" });
		expect(meta).toContainEqual({
			name: "description",
			content: "0 items on Pouch",
		});
	});
});
