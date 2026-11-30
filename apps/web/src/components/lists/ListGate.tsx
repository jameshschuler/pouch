import { useQuery } from "@tanstack/react-query";
import { ErrorState } from "#/components/shared/ErrorState";
import { NotFound } from "#/components/shared/NotFound";
import { Skeleton } from "#/components/ui/skeleton";
import { ApiError } from "#/lib/http-errors";
import { listQuery } from "#/lib/queries";
import type { List } from "#/types/api";

interface ListGateProps {
	listId: string;
	children: (list: List) => React.ReactNode;
}

export function ListGate({ listId, children }: ListGateProps) {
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
		return children(list);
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
