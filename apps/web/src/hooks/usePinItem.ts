import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { replaceItem } from "#/lib/lists";
import { listQuery } from "#/lib/queries";
import type { Item } from "#/types/api";

interface PinItemInput {
	itemId: string;
	pinned: boolean;
}

export function usePinItem(slug: string) {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: ({ itemId, pinned }: PinItemInput) =>
			api<Item>(
				`/lists/${encodeURIComponent(slug)}/items/${encodeURIComponent(itemId)}/pin`,
				{ method: pinned ? "PUT" : "DELETE" },
			),
		onSuccess: (updated) => {
			queryClient.setQueryData(
				listQuery(slug).queryKey,
				(list) => list && replaceItem(list, updated),
			);
		},
	});
}
