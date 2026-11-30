interface ListFields {
	id: string;
	title: string;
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
