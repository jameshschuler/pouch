import type { BookSearchResult } from "#/types/books";
import { ApiError } from "./http-errors";

const searchUrl = "https://openlibrary.org/search.json";
const searchFields = "key,title,author_name,cover_i,first_publish_year";
const searchLimit = 20;
const minSearchLength = 2;
// Search results barely change, so reopening the dialog or refocusing the tab doesn't search again.
export const searchStaleMs = 5 * 60 * 1000;
const searchTimeoutMs = 10_000;

export class SearchTimeoutError extends Error {
	constructor() {
		super(`it took longer than ${searchTimeoutMs / 1000} seconds`);
	}
}

interface SearchDoc {
	key: string;
	title: string;
	author_name?: string[];
	cover_i?: number;
	first_publish_year?: number;
}

export async function searchBooks(
	query: string,
	signal?: AbortSignal,
): Promise<BookSearchResult[]> {
	const params = new URLSearchParams({
		q: query,
		fields: searchFields,
		limit: String(searchLimit),
	});
	const controller = new AbortController();
	let timedOut = false;
	const timer = setTimeout(() => {
		timedOut = true;
		controller.abort();
	}, searchTimeoutMs);
	signal?.addEventListener("abort", () => controller.abort(signal.reason), {
		once: true,
	});

	try {
		const response = await fetch(`${searchUrl}?${params}`, {
			signal: controller.signal,
		});
		if (!response.ok) {
			throw new ApiError(
				response.status,
				`Open Library search failed (${response.status})`,
			);
		}
		const body: { docs: SearchDoc[] } = await response.json();
		return body.docs.map(toSearchResult);
	} catch (error) {
		throw timedOut ? new SearchTimeoutError() : error;
	} finally {
		clearTimeout(timer);
	}
}

export function isSearchable(query: string): boolean {
	return query.length >= minSearchLength;
}

export function coverUrl(coverId: number): string {
	return `https://covers.openlibrary.org/b/id/${coverId}-M.jpg`;
}

function toSearchResult(doc: SearchDoc): BookSearchResult {
	const coverId = doc.cover_i && doc.cover_i > 0 ? doc.cover_i : undefined;
	return {
		workId: doc.key.replace("/works/", ""),
		title: doc.title,
		authors: doc.author_name ?? [],
		coverId,
		coverUrl: coverId ? coverUrl(coverId) : undefined,
		firstPublishYear: doc.first_publish_year,
	};
}
