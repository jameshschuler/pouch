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
	items: Item[];
}

export interface Item {
	id: string;
	source: "manual" | "openlibrary";
	workId: string | null;
	title: string;
	authors: string[];
	publishedYear: number | null;
	imageUrl: string | null;
	url: string | null;
	notes: string | null;
	createdAt: string;
}

export interface NewBookItem {
	title: string;
	workId: string;
	authors: string[];
	publishedYear?: number;
	coverId?: number;
}

export interface NewManualItem {
	title: string;
	url: string;
	imageUrl: string;
	notes: string;
}

export interface LinkPreview {
	title: string;
	description: string;
	imageUrl: string;
}

export type NewItem = NewBookItem | NewManualItem;

export interface ListSummary extends ListFields {
	itemCount: number;
}

export interface OpenedEditLink {
	shareSlug: string;
}
