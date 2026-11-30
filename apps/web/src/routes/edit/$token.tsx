import { createFileRoute } from "@tanstack/react-router";
import { EditLinkNotFound } from "#/components/edit-links/EditLinkNotFound";
import { ListLinkError } from "#/components/edit-links/ListLinkError";
import { ListLinkPending } from "#/components/edit-links/ListLinkPending";
import { openListLinkAndRedirect } from "#/lib/edit-links";

export const Route = createFileRoute("/edit/$token")({
	ssr: false,
	preload: false,
	loader: ({ params, context }) =>
		openListLinkAndRedirect("edit", params.token, context.queryClient),
	pendingComponent: ListLinkPending,
	notFoundComponent: EditLinkNotFound,
	errorComponent: ListLinkError,
});
