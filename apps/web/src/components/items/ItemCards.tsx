import type { Item, ItemView } from "#/types/api";
import { ItemCard } from "./ItemCard";

interface ItemCardsProps {
	label: string;
	items: Item[];
	slug: string;
	view: ItemView;
}

export function ItemCards({ label, items, slug, view }: ItemCardsProps) {
	return (
		<ul aria-label={label} className="flex flex-col gap-3">
			{items.map((item) => (
				<ItemCard key={item.id} item={item} slug={slug} view={view} />
			))}
		</ul>
	);
}
