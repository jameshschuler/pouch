import { useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import { SaveListsNotice } from "#/components/account/SaveListsNotice";
import { ErrorState } from "#/components/shared/ErrorState";
import { Button } from "#/components/ui/button";
import { useSaveListsNudge } from "#/hooks/useSaveListsNudge";
import { groupByRecency } from "#/lib/lists";
import { listsQuery } from "#/lib/queries";
import { ImportListDialog } from "./ImportListDialog";
import { ListCard } from "./ListCard";
import { ListCardsSkeleton } from "./ListCardsSkeleton";
import { ListsEmptyState } from "./ListsEmptyState";
import { NewListDialog } from "./NewListDialog";

export function YourLists() {
	const { data: lists, error, isPending, refetch } = useQuery(listsQuery);
	const nudge = useSaveListsNudge((lists?.length ?? 0) > 0);

	return (
		<section className="flex flex-col gap-6">
			<div className="flex items-center justify-between gap-3">
				<h1 className="text-xl font-bold">Your lists</h1>
				{lists && lists.length > 0 && (
					<div className="flex items-center gap-2">
						<ImportListDialog
							trigger={
								<Button variant="outline" size="sm">
									Import
								</Button>
							}
						/>
						<NewListDialog
							trigger={
								<Button size="sm">
									<Plus data-icon="inline-start" />
									New list
								</Button>
							}
						/>
					</div>
				)}
			</div>
			{nudge.show && <SaveListsNotice onDismiss={nudge.dismiss} />}
			{lists ? (
				lists.length === 0 ? (
					<ListsEmptyState />
				) : (
					groupByRecency(lists, new Date()).map((group) => (
						<section key={group.label} className="flex flex-col gap-3">
							<h2 className="text-base font-medium text-muted-foreground">
								{group.label}
							</h2>
							<ul
								aria-label={group.label}
								className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3"
							>
								{group.lists.map((list) => (
									<ListCard key={list.id} list={list} />
								))}
							</ul>
						</section>
					))
				)
			) : isPending ? (
				<ListCardsSkeleton />
			) : (
				<ErrorState
					message={`Couldn't load your lists: ${error?.message}`}
					onRetry={() => refetch()}
				/>
			)}
		</section>
	);
}
