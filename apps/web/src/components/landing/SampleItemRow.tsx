import { cn } from "cn";
import { ItemImage } from "#/components/items/ItemImage";
import { ItemSummary } from "#/components/items/ItemSummary";
import type { Item } from "#/types/api";

export function SampleItemRow({ item }: { item: Item }) {
	return (
		<li className="flex min-w-0 gap-3 rounded-lg border border-border bg-card p-4">
			<ItemImage url={item.imageUrl} />
			<div
				className={cn(
					"flex min-w-0 flex-1 flex-col gap-0.5",
					item.boughtAt !== null && "opacity-60",
				)}
			>
				<ItemSummary item={item} />
			</div>
		</li>
	);
}
