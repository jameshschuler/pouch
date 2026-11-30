import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { ApiError } from "#/lib/http-errors";
import { listQuery, listsQuery } from "#/lib/queries";
import type { Item, NewItem } from "#/types/api";

export function useAddItem(slug: string) {
	const queryClient = useQueryClient();
	const listKey = listQuery(slug).queryKey;

	return useMutation({
		mutationFn: (input: NewItem) =>
			api<Item>(`/lists/${encodeURIComponent(slug)}/items`, {
				method: "POST",
				body: JSON.stringify(input),
			}),
		onSuccess: (item) => {
			queryClient.setQueryData(
				listKey,
				(list) => list && { ...list, items: [item, ...list.items] },
			);
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
		},
		onError: (error) => {
			if (error instanceof ApiError && error.status === 409) {
				queryClient.invalidateQueries({ queryKey: listKey, exact: true });
			}
		},
	});
}
