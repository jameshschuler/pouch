import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import type { LinkPreview, List, ListSummary } from "#/types/api";
import { api } from "./api";
import { shouldRetry } from "./http-errors";
import { SearchTimeoutError, searchBooks, searchStaleMs } from "./openlibrary";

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

export const linkPreviewQuery = (url: string) =>
	queryOptions({
		queryKey: ["link-preview", url],
		queryFn: () =>
			api<LinkPreview>("/link-previews", {
				method: "POST",
				body: JSON.stringify({ url }),
			}),
		staleTime: Number.POSITIVE_INFINITY,
	});
