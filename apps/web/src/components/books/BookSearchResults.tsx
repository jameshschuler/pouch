import { useQuery } from "@tanstack/react-query";
import { cn } from "cn";
import { ErrorState } from "#/components/shared/ErrorState";
import { Notice } from "#/components/shared/Notice";
import { bookSearchQuery } from "#/lib/queries";
import { BookResult } from "./BookResult";
import { BookResultsSkeleton } from "./BookResultsSkeleton";

export function BookSearchResults({ query }: { query: string }) {
	const {
		data: books,
		error,
		isPending,
		isPlaceholderData,
		refetch,
	} = useQuery(bookSearchQuery(query));

	if (books?.length === 0 && !isPlaceholderData) {
		return (
			<Notice
				title="No books found"
				description="Check the spelling, or try the author's name or the ISBN."
			/>
		);
	}
	if (books) {
		return (
			<ul
				aria-label="Search results"
				aria-busy={isPlaceholderData}
				className={cn(
					"flex flex-col gap-2 transition-opacity",
					isPlaceholderData && "opacity-60",
				)}
			>
				{books.map((book) => (
					<BookResult key={book.workId} book={book} />
				))}
			</ul>
		);
	}
	if (isPending) {
		return <BookResultsSkeleton />;
	}
	return (
		<ErrorState
			message={`Couldn't search Open Library: ${error?.message}`}
			onRetry={() => refetch()}
		/>
	);
}
