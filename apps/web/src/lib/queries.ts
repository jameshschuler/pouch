import { queryOptions } from "@tanstack/react-query";
import type { List, ListSummary } from "#/types/api";
import { api } from "./api";

export const listsQuery = queryOptions({
	queryKey: ["lists"],
	queryFn: () => api<ListSummary[]>("/lists"),
});

export const listQuery = (id: string) =>
	queryOptions({
		queryKey: ["lists", id],
		queryFn: () => api<List>(`/lists/${encodeURIComponent(id)}`),
	});
