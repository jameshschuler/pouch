import { Trash2Icon } from "lucide-react";
import { ConfirmDialog } from "#/components/shared/ConfirmDialog";
import { Button } from "#/components/ui/button";
import { useDeleteList } from "#/hooks/useDeleteList";
import { formatItemCount } from "#/lib/lists";
import type { List } from "#/types/api";

export function DeleteListButton({ list }: { list: List }) {
	const deleteList = useDeleteList();

	return (
		<ConfirmDialog
			trigger={
				<Button variant="destructive" size="icon" aria-label="Delete list">
					<Trash2Icon />
				</Button>
			}
			title={`Delete ${list.title}?`}
			description={`This deletes the list and its ${formatItemCount(list.items.length)} for everyone who can open it. It can't be undone.`}
			confirmLabel="Delete list"
			pending={deleteList.isPending}
			error={deleteList.error}
			onConfirm={() => deleteList.mutate(list.shareSlug)}
		/>
	);
}
