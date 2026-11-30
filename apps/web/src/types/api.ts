export type ListType = "books" | "anything";

interface ListFields {
	id: string;
	title: string;
	type: ListType;
	shareSlug: string;
	createdAt: string;
}

export interface List extends ListFields {
	editToken: string;
}

export interface ListSummary extends ListFields {
	itemCount: number;
}

export interface OpenedEditLink {
	listId: string;
}
