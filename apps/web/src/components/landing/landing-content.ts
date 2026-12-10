import type { Item } from "#/types/api";

export const landingSteps = [
	{
		title: "Make a list",
		description:
			"Paste a link from any store, or search for a book. Pouch fills in the name.",
	},
	{
		title: "Share one link",
		description: "Family opens it on any phone. No account needed.",
	},
	{
		title: "No doubles",
		description:
			"Givers mark what they've purchased, so nobody buys the same thing twice.",
	},
	{
		title: "Plan it together",
		description: "Invite a partner to add items too, and see who added what.",
	},
];

const sampleItem = (
	id: string,
	title: string,
	store: string,
	priceCents: number,
	purchased = false,
): Item => ({
	id,
	source: "manual",
	workId: null,
	title,
	authors: [],
	publishedYear: null,
	isbn: null,
	imageUrl: null,
	url: null,
	store,
	priceCents,
	currency: "USD",
	previewPending: false,
	pinnedAt: null,
	notes: null,
	boughtAt: purchased ? "2026-12-01T09:30:00Z" : null,
	addedBy: null,
	addedByYou: false,
	createdAt: "2026-11-28T09:30:00Z",
});

export const sampleList = {
	title: "Theo's 2nd birthday",
	toBuy: [
		sampleItem("rings", "Wooden stacking rings", "Lovevery", 1800),
		sampleItem("silks", "Play silks, rainbow set of 3", "Sarah's Silks", 4200),
	],
	purchased: [sampleItem("board", "Balance board", "Kinderfeets", 8900, true)],
};
