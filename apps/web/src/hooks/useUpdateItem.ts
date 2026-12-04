import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { replaceItem } from "#/lib/lists";
import { listQuery, listsQuery } from "#/lib/queries";
import type { Item, NewItem } from "#/types/api";

interface UpdateItemInput {
	itemId: string;
	item: NewItem;
}

export function useUpdateItem(slug: string) {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: ({ itemId, item }: UpdateItemInput) =>
			api<Item>(
				`/lists/${encodeURIComponent(slug)}/items/${encodeURIComponent(itemId)}`,
				{ method: "PATCH", body: JSON.stringify(item) },
			),
		onSuccess: (updated) => {
			queryClient.setQueryData(
				listQuery(slug).queryKey,
				(list) => list && replaceItem(list, updated),
			);
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
		},
	});
}
