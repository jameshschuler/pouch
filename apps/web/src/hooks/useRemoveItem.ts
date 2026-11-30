import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { listQuery, listsQuery } from "#/lib/queries";

export function useRemoveItem(slug: string) {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: (itemId: string) =>
			api<void>(
				`/lists/${encodeURIComponent(slug)}/items/${encodeURIComponent(itemId)}`,
				{ method: "DELETE" },
			),
		onSuccess: (_, itemId) => {
			queryClient.setQueryData(
				listQuery(slug).queryKey,
				(list) =>
					list && {
						...list,
						items: list.items.filter((item) => item.id !== itemId),
					},
			);
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
		},
	});
}
