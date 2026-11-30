import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { api } from "#/lib/api";
import { listQuery, listsQuery } from "#/lib/queries";
import type { List, ListType } from "#/types/api";

interface CreateListInput {
	title: string;
	type: ListType;
}

export function useCreateList() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();

	return useMutation({
		mutationFn: (input: CreateListInput) =>
			api<List>("/lists", { method: "POST", body: JSON.stringify(input) }),
		onSuccess: (list) => {
			queryClient.setQueryData(listQuery(list.shareSlug).queryKey, list);
			navigate({ to: "/lists/$slug", params: { slug: list.shareSlug } });
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
		},
	});
}
