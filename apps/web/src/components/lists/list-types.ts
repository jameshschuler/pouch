import type { ListType } from "#/types/api";

interface ListTypeCopy {
	label: string;
	description: string;
}

export const listTypes: Record<ListType, ListTypeCopy> = {
	books: {
		label: "Books",
		description: "Add books from Open Library.",
	},
	anything: {
		label: "Anything",
		description: "Add anything, with an optional link.",
	},
};
