import { formatAuthors } from "#/lib/books";
import type { BookSearchResult } from "#/types/books";
import { BookCover } from "./BookCover";

export function BookResult({ book }: { book: BookSearchResult }) {
	const authors = formatAuthors(book.authors);
	return (
		<li className="flex min-w-0 gap-3 rounded-lg border border-border p-3">
			<BookCover url={book.coverUrl} />
			<div className="flex min-w-0 flex-col gap-0.5">
				<p className="line-clamp-2 text-sm font-medium">{book.title}</p>
				{authors && (
					<p className="truncate text-sm text-muted-foreground">{authors}</p>
				)}
				{book.firstPublishYear !== undefined && (
					<p className="text-xs whitespace-nowrap text-muted-foreground tabular-nums">
						{book.firstPublishYear}
					</p>
				)}
			</div>
		</li>
	);
}
