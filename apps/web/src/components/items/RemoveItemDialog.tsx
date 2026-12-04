import { ConfirmDialog } from "#/components/shared/ConfirmDialog";
import { useRemoveItem } from "#/hooks/useRemoveItem";
import type { Item } from "#/types/api";

interface RemoveItemDialogProps {
	item: Item;
	slug: string;
	open: boolean;
	onOpenChange: (open: boolean) => void;
}

export function RemoveItemDialog({
	item,
	slug,
	open,
	onOpenChange,
}: RemoveItemDialogProps) {
	const removeItem = useRemoveItem(slug);

	return (
		<ConfirmDialog
			open={open}
			onOpenChange={onOpenChange}
			title={`Remove ${item.title}?`}
			description="This removes it from the list."
			confirmLabel="Remove"
			pending={removeItem.isPending}
			error={removeItem.error}
			onConfirm={() => removeItem.mutate(item.id)}
		/>
	);
}
