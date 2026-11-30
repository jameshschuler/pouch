import { useMutation, useQueryClient } from "@tanstack/react-query";
import { publicApi } from "#/lib/public-api";
import { listQuery, sharedListQuery } from "#/lib/queries";
import type { Item } from "#/types/api";

interface SetBoughtInput {
	itemId: string;
	bought: boolean;
}

export function useSetBought(slug: string) {
	const queryClient = useQueryClient();
	const sharedKey = sharedListQuery(slug).queryKey;

	return useMutation({
		mutationFn: ({ itemId, bought }: SetBoughtInput) =>
			publicApi<Item>(
				`/shared-lists/${encodeURIComponent(slug)}/items/${encodeURIComponent(itemId)}/bought`,
				{ method: bought ? "PUT" : "DELETE" },
			),
		onSuccess: (updated) => {
			queryClient.setQueryData(
				sharedKey,
				(list) =>
					list && {
						...list,
						items: list.items.map((item) =>
							item.id === updated.id ? updated : item,
						),
					},
			);
			queryClient.invalidateQueries({ queryKey: sharedKey, exact: true });
			queryClient.invalidateQueries({
				queryKey: listQuery(slug).queryKey,
				exact: true,
			});
		},
	});
}
