import { Notice } from "#/components/shared/Notice";
import type { Item } from "#/types/api";
import { ItemCard } from "./ItemCard";

interface ItemListProps {
	items: Item[];
	editableSlug?: string;
}

export function ItemList({ items, editableSlug }: ItemListProps) {
	if (items.length === 0) {
		return (
			<Notice
				title="No items yet"
				description={editableSlug ? "Add your first item." : undefined}
			/>
		);
	}
	return (
		<ul aria-label="Items" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
			{items.map((item) => (
				<ItemCard key={item.id} item={item} editableSlug={editableSlug} />
			))}
		</ul>
	);
}
