import { Trash2Icon } from "lucide-react";
import { ConfirmDialog } from "#/components/shared/ConfirmDialog";
import { Button } from "#/components/ui/button";
import { useRemoveItem } from "#/hooks/useRemoveItem";
import type { Item } from "#/types/api";

interface RemoveItemButtonProps {
	item: Item;
	slug: string;
}

export function RemoveItemButton({ item, slug }: RemoveItemButtonProps) {
	const removeItem = useRemoveItem(slug);

	return (
		<ConfirmDialog
			trigger={
				<Button
					variant="ghost"
					size="icon-sm"
					aria-label={`Remove ${item.title}`}
				>
					<Trash2Icon />
				</Button>
			}
			title={`Remove ${item.title}?`}
			description="It comes off the list for everyone who can open it."
			confirmLabel="Remove"
			pending={removeItem.isPending}
			error={removeItem.error}
			onConfirm={() => removeItem.mutate(item.id)}
		/>
	);
}
