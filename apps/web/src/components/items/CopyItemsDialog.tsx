import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { ErrorState } from "#/components/shared/ErrorState";
import { SheetDialogContent } from "#/components/shared/SheetDialogContent";
import { Button } from "#/components/ui/button";
import { Dialog, DialogHeader, DialogTitle } from "#/components/ui/dialog";
import { Skeleton } from "#/components/ui/skeleton";
import { formatItemCount } from "#/lib/lists";
import { listsQuery } from "#/lib/queries";
import type { List } from "#/types/api";
import { CopyItemsForm } from "./CopyItemsForm";

interface CopyItemsDialogProps {
	list: List;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

export function CopyItemsDialog({
	list,
	open,
	onOpenChange,
}: CopyItemsDialogProps) {
	const { data: lists, error, refetch } = useQuery(listsQuery);
	const [skipped, setSkipped] = useState<number | null>(null);
	const targets = (lists ?? [])
		.filter(
			(other) => other.type === list.type && other.shareSlug !== list.shareSlug,
		)
		.map((other) => ({ value: other.shareSlug, label: other.title }));

	function handleCopied(copied: number, total: number) {
		if (copied === total) {
			onOpenChange(false);
		} else {
			setSkipped(total - copied);
		}
	}

	return (
		<Dialog open={open} onOpenChange={onOpenChange}>
			<SheetDialogContent>
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">Copy items</DialogTitle>
				</DialogHeader>
				{skipped !== null ? (
					<>
						<p className="text-sm text-muted-foreground">
							Skipped {formatItemCount(skipped)} already on that list.
						</p>
						<Button
							size="lg"
							onClick={() => onOpenChange(false)}
							className="sm:self-end"
						>
							Done
						</Button>
					</>
				) : lists ? (
					targets.length === 0 ? (
						<p className="text-sm text-muted-foreground">
							You don't have another list of this type to copy to.
						</p>
					) : (
						<CopyItemsForm
							list={list}
							targets={targets}
							onCopied={handleCopied}
						/>
					)
				) : error ? (
					<ErrorState
						message={`Couldn't load your lists: ${error.message}`}
						onRetry={() => refetch()}
					/>
				) : (
					<output
						aria-label="Loading your lists"
						className="flex flex-col gap-2"
					>
						<Skeleton className="h-8 w-full" />
						<Skeleton className="h-6 w-48" />
					</output>
				)}
			</SheetDialogContent>
		</Dialog>
	);
}
