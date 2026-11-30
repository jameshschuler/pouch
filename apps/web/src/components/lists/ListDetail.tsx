import { useQuery } from "@tanstack/react-query";
import { SaveEditLink } from "#/components/edit-links/SaveEditLink";
import { ErrorState } from "#/components/shared/ErrorState";
import { NotFound } from "#/components/shared/NotFound";
import { Notice } from "#/components/shared/Notice";
import { Skeleton } from "#/components/ui/skeleton";
import { ApiError } from "#/lib/api";
import { listQuery } from "#/lib/queries";

export function ListDetail({ listId }: { listId: string }) {
	const { data: list, error, isPending, refetch } = useQuery(listQuery(listId));

	if (error instanceof ApiError && error.status === 404) {
		return (
			<NotFound
				title="List not found"
				description="It may have been deleted, or it belongs to a different session."
			/>
		);
	}
	if (list) {
		return (
			<section className="flex flex-col gap-4">
				<h1 className="min-w-0 truncate text-lg font-semibold">{list.title}</h1>
				<SaveEditLink listId={list.id} editToken={list.editToken} />
				<Notice
					title="No books yet"
					description="Adding books from Open Library is coming next."
				/>
			</section>
		);
	}
	if (isPending) {
		return (
			<output aria-label="Loading list" className="flex flex-col gap-4">
				<Skeleton className="h-6 w-48" />
				<Skeleton className="h-16 w-full" />
			</output>
		);
	}
	return (
		<ErrorState
			message={`Couldn't load this list: ${error?.message}`}
			onRetry={() => refetch()}
		/>
	);
}
