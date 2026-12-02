import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { listQuery, listsQuery } from "#/lib/queries";
import type { ListSummary } from "#/types/api";

export function useRenameList(slug: string) {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: (title: string) =>
			api<ListSummary>(`/lists/${encodeURIComponent(slug)}`, {
				method: "PATCH",
				body: JSON.stringify({ title }),
			}),
		onSuccess: ({ title, updatedAt }) => {
			queryClient.setQueryData(
				listQuery(slug).queryKey,
				(list) => list && { ...list, title, updatedAt },
			);
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
		},
	});
}
