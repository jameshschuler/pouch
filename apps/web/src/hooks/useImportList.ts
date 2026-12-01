import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { api } from "#/lib/api";
import { listsQuery } from "#/lib/queries";
import type { ImportItem } from "#/lib/transfer";
import type { List, ListType } from "#/types/api";

interface ImportListInput {
	title: string;
	type: ListType;
	items: ImportItem[];
}

export function useImportList() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();

	return useMutation({
		mutationFn: (input: ImportListInput) =>
			api<List>("/lists/import", {
				method: "POST",
				body: JSON.stringify(input),
			}),
		onSuccess: (list) => {
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
			navigate({ to: "/lists/$slug", params: { slug: list.shareSlug } });
		},
	});
}
