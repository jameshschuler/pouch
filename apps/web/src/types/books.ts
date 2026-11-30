export interface BookSearchResult {
	workId: string;
	title: string;
	authors: string[];
	coverUrl?: string;
	firstPublishYear?: number;
}
