import { listTypes } from "#/components/lists/list-types";
import { Notice } from "#/components/shared/Notice";
import type { List } from "#/types/api";
import { ItemCard } from "./ItemCard";

export function ItemList({ list }: { list: List }) {
	if (list.items.length === 0) {
		return (
			<Notice
				title="No items yet"
				description={listTypes[list.type].emptyDescription}
			/>
		);
	}
	return (
		<ul aria-label="Items" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
			{list.items.map((item) => (
				<ItemCard key={item.id} item={item} slug={list.shareSlug} />
			))}
		</ul>
	);
}
