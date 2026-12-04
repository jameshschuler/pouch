import { ManualBookForm } from "#/components/books/ManualBookForm";
import { SheetDialogContent } from "#/components/shared/SheetDialogContent";
import { Dialog, DialogHeader, DialogTitle } from "#/components/ui/dialog";
import type { Item, ListType } from "#/types/api";
import { ManualItemForm } from "./ManualItemForm";

interface EditItemDialogProps {
	item: Item;
	slug: string;
	listType: ListType;
	onOpenChange: (open: boolean) => void;
}

export function EditItemDialog({
	item,
	slug,
	listType,
	onOpenChange,
}: EditItemDialogProps) {
	const close = () => onOpenChange(false);

	return (
		<Dialog open onOpenChange={onOpenChange}>
			<SheetDialogContent>
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">Edit item</DialogTitle>
				</DialogHeader>
				{listType === "books" ? (
					<ManualBookForm slug={slug} item={item} onDone={close} />
				) : (
					<ManualItemForm slug={slug} item={item} onDone={close} />
				)}
			</SheetDialogContent>
		</Dialog>
	);
}
