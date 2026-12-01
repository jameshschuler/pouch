import { useIsFetching } from "@tanstack/react-query";
import { Loader2Icon } from "lucide-react";
import { useState } from "react";
import { Input } from "#/components/ui/input";
import { useDebouncedValue } from "#/hooks/useDebouncedValue";
import { isSearchable } from "#/lib/openlibrary";
import { bookSearchQuery } from "#/lib/queries";
import { BookSearchResults } from "./BookSearchResults";

const typingPauseMs = 250;
const maxTypingWaitMs = 500;

export function BookSearch({ slug }: { slug: string }) {
	const [query, setQuery] = useState("");
	const typed = query.trim();
	const searchQuery = useDebouncedValue(typed, typingPauseMs, maxTypingWaitMs);
	const fetching =
		useIsFetching({
			queryKey: bookSearchQuery(searchQuery).queryKey,
			exact: true,
		}) > 0;
	const searching = fetching || (isSearchable(typed) && typed !== searchQuery);

	return (
		<>
			<div className="relative">
				<Input
					type="text"
					value={query}
					onChange={(event) => setQuery(event.target.value)}
					aria-label="Search books"
					placeholder="Goodnight Moon"
					enterKeyHint="search"
					autoComplete="off"
					className="pr-8"
				/>
				{searching && (
					<Loader2Icon
						aria-hidden
						className="absolute top-1/2 right-2.5 size-4 -translate-y-1/2 animate-spin text-muted-foreground"
					/>
				)}
				<output aria-live="polite" className="sr-only">
					{fetching ? "Searching Open Library" : ""}
				</output>
			</div>
			<div className="-mx-4 min-h-0 flex-1 overflow-y-auto px-4">
				{isSearchable(searchQuery) && (
					<BookSearchResults query={searchQuery} slug={slug} />
				)}
			</div>
		</>
	);
}
