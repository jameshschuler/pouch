import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { api } from "#/lib/api";
import { listQuery, listsQuery } from "#/lib/queries";
import type { ListLinks, ResettableLink } from "#/types/api";

export function useResetLink(slug: string) {
	const queryClient = useQueryClient();
	const navigate = useNavigate();

	return useMutation({
		mutationFn: (link: ResettableLink) =>
			api<ListLinks>(`/lists/${encodeURIComponent(slug)}/links/reset`, {
				method: "POST",
				body: JSON.stringify({ link }),
			}),
		onSuccess: async (links) => {
			const list = queryClient.getQueryData(listQuery(slug).queryKey);
			if (list) {
				queryClient.setQueryData(listQuery(links.shareSlug).queryKey, {
					...list,
					...links,
				});
			}
			queryClient.invalidateQueries({
				queryKey: listsQuery.queryKey,
				exact: true,
			});
			if (links.shareSlug !== slug) {
				await navigate({
					to: "/lists/$slug",
					params: { slug: links.shareSlug },
					replace: true,
				});
				queryClient.removeQueries({
					queryKey: listQuery(slug).queryKey,
					exact: true,
				});
			}
		},
	});
}
