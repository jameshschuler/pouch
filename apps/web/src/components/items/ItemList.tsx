import { Notice } from "#/components/shared/Notice";
import { groupByStore, splitBought } from "#/lib/lists";
import type { Item, ListType, Viewer } from "#/types/api";
import { ItemCards } from "./ItemCards";
import { ItemSection } from "./ItemSection";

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
	const groups = groupByStore(toBuy);
	const byStore = groups.some((group) => group.store !== null);
	return (
		<div className="flex flex-col gap-6">
			{byStore
				? groups.map((group) => (
						<ItemSection
							key={group.store ?? ""}
							title={group.store ?? "Other"}
							items={group.items}
							slug={slug}
							viewer={viewer}
							listType={listType}
						/>
					))
				: toBuy.length > 0 && (
						<ItemCards
							label="Items"
							items={toBuy}
							slug={slug}
							viewer={viewer}
							listType={listType}
						/>
					)}
			{bought.length > 0 && (
				<ItemSection
					title="Bought"
					items={bought}
					slug={slug}
					viewer={viewer}
					listType={listType}
				/>
			)}
		</div>
	);
}
