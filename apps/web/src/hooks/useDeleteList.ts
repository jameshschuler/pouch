import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { api } from "#/lib/api";
import { listQuery, listsQuery } from "#/lib/queries";

export function useDeleteList() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();

	return useMutation({
		mutationFn: (slug: string) =>
			api<void>(`/lists/${encodeURIComponent(slug)}`, { method: "DELETE" }),
		onSuccess: (_, slug) => {
			queryClient.setQueryData(listsQuery.queryKey, (lists) =>
				lists?.filter((list) => list.shareSlug !== slug),
			);
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
			navigate({ to: "/" }).then(() =>
				queryClient.removeQueries({
					queryKey: listQuery(slug).queryKey,
					exact: true,
				}),
			);
		},
	});
}
