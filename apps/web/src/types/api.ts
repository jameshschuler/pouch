export type ListType = "books" | "anything";

export interface ListFields {
	id: string;
	title: string;
	type: ListType;
	shareSlug: string;
	createdAt: string;
	updatedAt: string;
}

export interface List extends ListFields {
	role: MemberRole;
	editToken: string | null;
	collaboratorToken: string | null;
	members: Member[];
	names: Record<string, string>;
	items: Item[];
}

export type MemberRole = "owner" | "editor";

export interface Me {
	id: string;
	anonymous: boolean;
	displayName: string | null;
}

export type ResettableLink = "share" | "collaborator" | "edit";

export interface ListLinks {
	shareSlug: string;
	editToken: string;
	collaboratorToken: string;
}

export interface Member {
	userId: string;
	name: string | null;
	role: MemberRole;
	you: boolean;
}

export type Viewer = MemberRole | "giver";

export interface SharedList {
	title: string;
	type: ListType;
	items: Item[];
}

export interface Item {
	id: string;
	source: "manual" | "openlibrary";
	workId: string | null;
	title: string;
	authors: string[];
	publishedYear: number | null;
	isbn: string | null;
	imageUrl: string | null;
	url: string | null;
	store: string | null;
	priceCents: number | null;
	currency: string | null;
	previewPending: boolean;
	pinnedAt: string | null;
	notes: string | null;
	boughtAt: string | null;
	addedBy: string | null;
	addedByYou: boolean;
	createdAt: string;
}

export interface NewBookItem {
	title: string;
	workId?: string;
	authors: string[];
	publishedYear?: number;
	isbn?: string;
	coverId?: number;
	notes?: string;
}

export interface NewManualItem {
	title: string;
	url: string;
	notes: string;
	titleFromLink: boolean;
	priceCents?: number;
	currency?: string;
}

export type NewItem = NewBookItem | NewManualItem;

export interface ListPreviewItem {
	id: string;
	title: string;
	imageUrl: string | null;
}

export interface ListSummary extends ListFields {
	itemCount: number;
	preview: ListPreviewItem[];
}

export interface OpenedEditLink {
	shareSlug: string;
}
