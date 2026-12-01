import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { listQuery, listsQuery } from "#/lib/queries";

interface CopyItemsInput {
	itemIds: string[];
	toList: string;
}

export function useCopyItems(slug: string) {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: (input: CopyItemsInput) =>
			api<{ copied: number }>(`/lists/${encodeURIComponent(slug)}/items/copy`, {
				method: "POST",
				body: JSON.stringify(input),
			}),
		onSuccess: (_, { toList }) => {
			queryClient.invalidateQueries({
				queryKey: listQuery(toList).queryKey,
				exact: true,
			});
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
		},
	});
}
