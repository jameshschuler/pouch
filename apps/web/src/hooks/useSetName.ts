import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api } from "#/lib/api";
import { listsQuery, meQuery } from "#/lib/queries";

export function useSetName() {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: (displayName: string) =>
			api<void>("/me/name", {
				method: "PUT",
				body: JSON.stringify({ displayName }),
			}),
		onSuccess: () =>
			Promise.all([
				queryClient.invalidateQueries({ queryKey: listsQuery.queryKey }),
				queryClient.invalidateQueries({ queryKey: meQuery.queryKey }),
			]),
	});
}
