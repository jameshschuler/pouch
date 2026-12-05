import { Notice } from "#/components/shared/Notice";
import { useRefreshWhilePreviewing } from "#/hooks/useRefreshWhilePreviewing";
import { groupByStore, splitBought, splitPinned } from "#/lib/lists";
import type { Item, ListType, Viewer } from "#/types/api";
import { ItemCards } from "./ItemCards";
import { ItemSection } from "./ItemSection";
import { MostWantedSection } from "./MostWantedSection";

interface ItemListProps {
	items: Item[];
	slug: string;
	viewer: Viewer;
	listType: ListType;
}

export function ItemList({ items, slug, viewer, listType }: ItemListProps) {
	useRefreshWhilePreviewing(slug, items);
	if (items.length === 0) {
		return (
			<Notice
				title="No items yet"
				description={viewer === "giver" ? undefined : "Add your first item."}
			/>
		);
	}
	const { toBuy, bought } = splitBought(items);
	const { pinned, rest } = splitPinned(toBuy);
	const groups = groupByStore(rest);
	const byStore = groups.some((group) => group.store !== null);
	return (
		<div className="flex flex-col gap-6">
			{pinned.length > 0 && (
				<MostWantedSection
					items={pinned}
					slug={slug}
					viewer={viewer}
					listType={listType}
				/>
			)}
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
				: rest.length > 0 &&
					(pinned.length > 0 ? (
						<ItemSection
							title="Everything else"
							items={rest}
							slug={slug}
							viewer={viewer}
							listType={listType}
						/>
					) : (
						<ItemCards
							label="Items"
							items={rest}
							slug={slug}
							viewer={viewer}
							listType={listType}
						/>
					))}
			{bought.length > 0 && (
				<ItemSection
					title="Purchased"
					items={bought}
					slug={slug}
					viewer={viewer}
					listType={listType}
				/>
			)}
		</div>
	);
}
