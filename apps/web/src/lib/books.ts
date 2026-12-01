import type { NewBookItem } from "#/types/api";
import type { BookSearchResult } from "#/types/books";

const namedAuthors = 2;

export function formatAuthors(names: string[]): string {
	const authors = [...new Set(names)];
	if (authors.length <= namedAuthors) {
		return authors.join(" and ");
	}
	const others = authors.length - namedAuthors;
	return `${authors.slice(0, namedAuthors).join(", ")} and ${others} more`;
}

export function bookItem(book: BookSearchResult): NewBookItem {
	return {
		title: book.title,
		workId: book.workId,
		authors: book.authors,
		publishedYear: book.firstPublishYear,
		isbn: book.isbn,
		coverId: book.coverId,
	};
}
