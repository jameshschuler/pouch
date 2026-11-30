import { createFileRoute, notFound, redirect } from "@tanstack/react-router";
import { EditLinkError } from "#/components/edit-links/EditLinkError";
import { EditLinkNotFound } from "#/components/edit-links/EditLinkNotFound";
import { EditLinkPending } from "#/components/edit-links/EditLinkPending";
import { markEditLinkSaved, openEditLink } from "#/lib/edit-links";
import { ApiError } from "#/lib/http-errors";
import { listsQuery } from "#/lib/queries";

export const Route = createFileRoute("/edit/$token")({
	ssr: false,
	preload: false,
	loader: async ({ params, context }) => {
		const opened = await openEditLink(params.token).catch((error: unknown) => {
			if (error instanceof ApiError && error.status === 404) {
				throw notFound();
			}
			throw error;
		});
		markEditLinkSaved(localStorage, opened.listId);
		context.queryClient.invalidateQueries({ queryKey: listsQuery.queryKey });
		throw redirect({
			to: "/lists/$listId",
			params: { listId: opened.listId },
			replace: true,
		});
	},
	pendingComponent: EditLinkPending,
	notFoundComponent: EditLinkNotFound,
	errorComponent: EditLinkError,
});
