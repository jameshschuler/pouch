import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { listQuery } from "#/lib/queries";

export function useRemoveMember(slug: string) {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: (userId: string) =>
			api<void>(
				`/lists/${encodeURIComponent(slug)}/members/${encodeURIComponent(userId)}`,
				{ method: "DELETE" },
			),
		onSuccess: (_, userId) => {
			queryClient.setQueryData(
				listQuery(slug).queryKey,
				(list) =>
					list && {
						...list,
						members: list.members.filter((m) => m.userId !== userId),
					},
			);
		},
	});
}
