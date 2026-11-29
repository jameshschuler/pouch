import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { listQuery, listsQuery } from "#/lib/queries";
import type { List } from "#/types/api";

interface CreateListInput {
	title: string;
}

export function useCreateList() {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: (input: CreateListInput) =>
			api<List>("/lists", { method: "POST", body: JSON.stringify(input) }),
		onSuccess: (list) => {
			queryClient.setQueryData(listQuery(list.id).queryKey, list);
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
		},
	});
}
