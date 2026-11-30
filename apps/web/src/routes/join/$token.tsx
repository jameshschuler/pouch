import { createFileRoute } from "@tanstack/react-router";
import { CollaboratorLinkNotFound } from "#/components/edit-links/CollaboratorLinkNotFound";
import { ListLinkError } from "#/components/edit-links/ListLinkError";
import { ListLinkPending } from "#/components/edit-links/ListLinkPending";
import { openListLinkAndRedirect } from "#/lib/edit-links";

export const Route = createFileRoute("/join/$token")({
	ssr: false,
	preload: false,
	loader: ({ params, context }) =>
		openListLinkAndRedirect("collaborator", params.token, context.queryClient),
	pendingComponent: ListLinkPending,
	notFoundComponent: CollaboratorLinkNotFound,
	errorComponent: ListLinkError,
});
