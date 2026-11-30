import { useState } from "react";
import { Input } from "#/components/ui/input";
import { useDebouncedValue } from "#/hooks/useDebouncedValue";
import { isSearchable } from "#/lib/openlibrary";
import { BookSearchResults } from "./BookSearchResults";

const typingPauseMs = 300;

export function BookSearch() {
	const [query, setQuery] = useState("");
	const searchQuery = useDebouncedValue(query.trim(), typingPauseMs);

	return (
		<>
			<Input
				type="text"
				value={query}
				onChange={(event) => setQuery(event.target.value)}
				aria-label="Search books"
				placeholder="Goodnight Moon"
				enterKeyHint="search"
				autoComplete="off"
			/>
			<div className="-mx-4 min-h-0 flex-1 overflow-y-auto px-4">
				{isSearchable(searchQuery) && <BookSearchResults query={searchQuery} />}
			</div>
		</>
	);
}
