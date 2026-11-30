import type { ListType } from "#/types/api";

interface ListTypeCopy {
	label: string;
	description: string;
	emptyDescription: string;
	addDescription: string;
}

export const listTypes: Record<ListType, ListTypeCopy> = {
	books: {
		label: "Books",
		description:
			"Search Open Library to add books with their cover and author.",
		emptyDescription:
			"Add the first book you'd like. Search Open Library by title, author or ISBN.",
		addDescription: "Search Open Library for a book by title, author or ISBN.",
	},
	anything: {
		label: "Anything",
		description: "Add things by hand, with a link and a note.",
		emptyDescription:
			"Add the first thing you'd like, with a link to where it's sold if you have one.",
		addDescription:
			"Add something by hand. A link helps people find the right one.",
	},
};
