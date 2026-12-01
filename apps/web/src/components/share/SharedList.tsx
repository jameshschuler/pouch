import { useSuspenseQuery } from "@tanstack/react-query";
import { ItemList } from "#/components/items/ItemList";
import { formatItemCount } from "#/lib/lists";
import { sharedListQuery } from "#/lib/queries";

export function SharedList({ slug }: { slug: string }) {
	const { data: list } = useSuspenseQuery(sharedListQuery(slug));

	return (
		<section className="flex flex-col gap-4">
			<div className="flex min-w-0 flex-col gap-0.5">
				<h1 className="truncate font-heading text-xl font-bold">
					{list.title}
				</h1>
				<p className="text-sm text-muted-foreground tabular-nums">
					{formatItemCount(list.items.length)}
				</p>
			</div>
			<ItemList
				items={list.items}
				slug={slug}
				viewer="giver"
				listType={list.type}
			/>
		</section>
	);
}
