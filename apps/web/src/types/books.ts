export interface BookSearchResult {
	workId: string;
	title: string;
	authors: string[];
	coverId?: number;
	coverUrl?: string;
	firstPublishYear?: number;
	isbn?: string;
}
