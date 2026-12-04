import type { Item, ListType, Viewer } from "#/types/api";
import { ItemCards } from "./ItemCards";

interface ItemSectionProps {
	title: string;
	items: Item[];
	slug: string;
	viewer: Viewer;
	listType: ListType;
}

export function ItemSection({
	title,
	items,
	slug,
	viewer,
	listType,
}: ItemSectionProps) {
	return (
		<section className="flex flex-col gap-3">
			<h2 className="truncate text-base font-medium text-muted-foreground">
				{title}
			</h2>
			<ItemCards
				label={title}
				items={items}
				slug={slug}
				viewer={viewer}
				listType={listType}
			/>
		</section>
	);
}
