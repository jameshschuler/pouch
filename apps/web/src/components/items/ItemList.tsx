import { Notice } from "#/components/shared/Notice";
import { splitBought } from "#/lib/lists";
import type { Item, ItemView } from "#/types/api";
import { ItemCards } from "./ItemCards";

interface ItemListProps {
	items: Item[];
	slug: string;
	view: ItemView;
}

export function ItemList({ items, slug, view }: ItemListProps) {
	if (items.length === 0) {
		return (
			<Notice
				title="No items yet"
				description={view === "owner" ? "Add your first item." : undefined}
			/>
		);
	}
	const { toBuy, bought } = splitBought(items);
	return (
		<div className="flex flex-col gap-6">
			{toBuy.length > 0 && (
				<ItemCards label="Items" items={toBuy} slug={slug} view={view} />
			)}
			{bought.length > 0 && (
				<section className="flex flex-col gap-3">
					<h2 className="text-sm font-medium text-muted-foreground">Bought</h2>
					<ItemCards label="Bought" items={bought} slug={slug} view={view} />
				</section>
			)}
		</div>
	);
}
