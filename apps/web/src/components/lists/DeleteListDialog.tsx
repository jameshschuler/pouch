import { ConfirmDialog } from "#/components/shared/ConfirmDialog";
import { useDeleteList } from "#/hooks/useDeleteList";
import { formatItemCount } from "#/lib/lists";
import type { List } from "#/types/api";

interface DeleteListDialogProps {
	list: List;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

export function DeleteListDialog({
	list,
	open,
	onOpenChange,
}: DeleteListDialogProps) {
	const deleteList = useDeleteList();

	return (
		<ConfirmDialog
			open={open}
			onOpenChange={onOpenChange}
			title={`Delete ${list.title}?`}
			description={`This deletes the list and its ${formatItemCount(list.items.length)}. It can't be undone.`}
			confirmLabel="Delete"
			pending={deleteList.isPending}
			error={deleteList.error}
			onConfirm={() => deleteList.mutate(list.shareSlug)}
		/>
	);
}
