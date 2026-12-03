import { Notice } from "#/components/shared/Notice";
import { splitBought } from "#/lib/lists";
import type { Item, ListType, Viewer } from "#/types/api";
import { ItemCards } from "./ItemCards";

interface ItemListProps {
	items: Item[];
	slug: string;
	viewer: Viewer;
	listType: ListType;
}

export function ItemList({ items, slug, viewer, listType }: ItemListProps) {
	if (items.length === 0) {
		return (
			<Notice
				title="No items yet"
				description={viewer === "giver" ? undefined : "Add your first item."}
			/>
		);
	}
	const { toBuy, bought } = splitBought(items);
	return (
		<div className="flex flex-col gap-6">
			{toBuy.length > 0 && (
				<ItemCards
					label="Items"
					items={toBuy}
					slug={slug}
					viewer={viewer}
					listType={listType}
				/>
			)}
			{bought.length > 0 && (
				<section className="flex flex-col gap-3">
					<h2 className="text-base font-medium text-muted-foreground">
						Bought
					</h2>
					<ItemCards
						label="Bought"
						items={bought}
						slug={slug}
						viewer={viewer}
						listType={listType}
					/>
				</section>
			)}
		</div>
	);
}
