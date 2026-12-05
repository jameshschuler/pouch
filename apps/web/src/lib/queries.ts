import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { List, ListSummary, Me, SharedList } from "#/types/api";
import { api } from "./api";
import { shouldRetry } from "./http-errors";
import { SearchTimeoutError, searchBooks, searchStaleMs } from "./openlibrary";
import { publicApi } from "./public-api";

export const meQuery = queryOptions({
	queryKey: ["me"],
	queryFn: () => api<Me>("/me"),
});

export const listsQuery = queryOptions({
	queryKey: ["lists"],
	queryFn: () => api<ListSummary[]>("/lists"),
});

export const listQuery = (slug: string) =>
	queryOptions({
		queryKey: ["lists", slug],
		queryFn: () => api<List>(`/lists/${encodeURIComponent(slug)}`),
	});

export const bookSearchQuery = (query: string) =>
	queryOptions({
		queryKey: ["book-search", query],
		queryFn: ({ signal }) => searchBooks(query, signal),
		placeholderData: keepPreviousData,
		staleTime: searchStaleMs,
		retry: (failureCount, error) =>
			!(error instanceof SearchTimeoutError) &&
			shouldRetry(failureCount, error),
	});

// Long enough that the page doesn't fetch again right after the server rendered it.
const sharedListStaleMs = 30_000;

export const sharedListQuery = (slug: string) =>
	queryOptions({
		queryKey: ["shared-lists", slug],
		queryFn: () =>
			publicApi<SharedList>(`/shared-lists/${encodeURIComponent(slug)}`),
		staleTime: sharedListStaleMs,
	});
