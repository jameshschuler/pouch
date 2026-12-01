import type { Item, ListType, Viewer } from "#/types/api";
import { ItemCard } from "./ItemCard";

interface ItemCardsProps {
	label: string;
	items: Item[];
	slug: string;
	viewer: Viewer;
	listType: ListType;
}

export function ItemCards({
	label,
	items,
	slug,
	viewer,
	listType,
}: ItemCardsProps) {
	return (
		<ul aria-label={label} className="flex flex-col gap-3">
			{items.map((item) => (
				<ItemCard
					key={item.id}
					item={item}
					slug={slug}
					viewer={viewer}
					listType={listType}
				/>
			))}
		</ul>
	);
}
