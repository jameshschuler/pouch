import { cn } from "cn";
import { BookCover } from "#/components/books/BookCover";
import { BookDetails } from "#/components/books/BookDetails";
import { formatWhen } from "#/lib/dates";
import { canChangeItem } from "#/lib/lists";
import type { Item, ListType, Viewer } from "#/types/api";
import { BoughtButton } from "./BoughtButton";
import { ItemActionsMenu } from "./ItemActionsMenu";

interface ItemCardProps {
	item: Item;
	slug: string;
	viewer: Viewer;
	listType: ListType;
}

export function ItemCard({ item, slug, viewer, listType }: ItemCardProps) {
	const bought = item.boughtAt !== null;

	return (
		<li className="flex min-w-0 gap-3 rounded-lg border border-border bg-card p-4">
			{listType === "books" && <BookCover url={item.imageUrl ?? undefined} />}
			<div
				className={cn(
					"flex min-w-0 flex-1 flex-col gap-0.5",
					bought && "opacity-60",
				)}
			>
				<BookDetails
					title={item.title}
					authors={item.authors}
					year={item.publishedYear}
					isbn={item.isbn}
				/>
				{item.url && (
					<a
						href={item.url}
						target="_blank"
						rel="noopener noreferrer"
						className="max-w-full self-start truncate rounded-xs text-base text-muted-foreground underline-offset-4 outline-none hover:text-foreground hover:underline focus-visible:ring-3 focus-visible:ring-ring/50"
					>
						{item.store}
					</a>
				)}
				{item.notes && (
					<p className="text-base break-words whitespace-pre-line text-muted-foreground">
						{item.notes}
					</p>
				)}
				{viewer !== "giver" && (
					<p className="text-xs text-muted-foreground">
						Added {formatWhen(item.createdAt, new Date())}
					</p>
				)}
			</div>
			{viewer === "giver" ? (
				<BoughtButton item={item} slug={slug} />
			) : (
				<ItemActionsMenu
					item={item}
					slug={slug}
					listType={listType}
					canChange={canChangeItem(viewer, item)}
				/>
			)}
		</li>
	);
}
