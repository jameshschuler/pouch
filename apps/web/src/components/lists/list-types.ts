import type { ListType } from "#/types/api";

interface ListTypeCopy {
	label: string;
	description: string;
	emptyDescription: string;
}

export const listTypes: Record<ListType, ListTypeCopy> = {
	books: {
		label: "Books",
		description:
			"Search Open Library to add books with their cover and author.",
		emptyDescription:
			"Add the first book you'd like. Search Open Library by title, author or ISBN.",
	},
	anything: {
		label: "Anything",
		description: "Add things by hand, with a link and a note.",
		emptyDescription: "Adding things by hand is coming next.",
	},
};
