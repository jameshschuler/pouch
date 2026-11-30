import { createFileRoute, notFound } from "@tanstack/react-router";
import { SharedList } from "#/components/share/SharedList";
import { SharedListError } from "#/components/share/SharedListError";
import { SharedListNotFound } from "#/components/share/SharedListNotFound";
import { ApiError } from "#/lib/http-errors";
import { sharedListQuery } from "#/lib/queries";
import { shareMeta } from "#/lib/share";

export const Route = createFileRoute("/l/$slug")({
	loader: ({ context, params }) =>
		context.queryClient
			.query(sharedListQuery(params.slug))
			.catch((error: unknown) => {
				if (error instanceof ApiError && error.status === 404) {
					throw notFound();
				}
				throw error;
			}),
	head: ({ loaderData }) => ({ meta: loaderData ? shareMeta(loaderData) : [] }),
	component: SharedListPage,
	notFoundComponent: SharedListNotFound,
	errorComponent: SharedListError,
});

function SharedListPage() {
	const { slug } = Route.useParams();
	return <SharedList slug={slug} />;
}
