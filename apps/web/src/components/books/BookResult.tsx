import { useQuery } from "@tanstack/react-query";
import { CheckIcon } from "lucide-react";
import { Button } from "#/components/ui/button";
import { useAddItem } from "#/hooks/useAddItem";
import { bookItem } from "#/lib/books";
import { ApiError } from "#/lib/http-errors";
import { listQuery } from "#/lib/queries";
import type { BookSearchResult } from "#/types/books";
import { BookCover } from "./BookCover";
import { BookDetails } from "./BookDetails";

interface BookResultProps {
	book: BookSearchResult;
	slug: string;
}

export function BookResult({ book, slug }: BookResultProps) {
	const { data: list } = useQuery(listQuery(slug));
	const addItem = useAddItem(slug);
	const onList = list?.items.some((item) => item.workId === book.workId);
	const failed =
		addItem.error &&
		!(addItem.error instanceof ApiError && addItem.error.status === 409);

	return (
		<li className="flex min-w-0 gap-3 rounded-lg border border-border bg-card p-4">
			<BookCover url={book.coverUrl} />
			<div className="flex min-w-0 flex-1 flex-col gap-0.5">
				<BookDetails
					title={book.title}
					authors={book.authors}
					year={book.firstPublishYear}
				/>
				{failed && (
					<p className="text-xs text-destructive">
						Couldn't add it: {addItem.error?.message}
					</p>
				)}
			</div>
			<Button
				variant={onList ? "ghost" : "outline"}
				size="sm"
				disabled={onList || addItem.isPending}
				onClick={() => addItem.mutate(bookItem(book))}
				className="self-center"
			>
				{onList ? (
					<>
						<CheckIcon data-icon="inline-start" />
						Added
					</>
				) : addItem.isPending ? (
					"Adding…"
				) : (
					"Add"
				)}
				<span className="sr-only"> {book.title}</span>
			</Button>
		</li>
	);
}
