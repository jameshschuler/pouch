export interface List {
	id: string;
	title: string;
	shareSlug: string;
	createdAt: string;
}

export interface ListSummary extends List {
	itemCount: number;
}
