import { cn } from "cn";
import { BookCover } from "#/components/books/BookCover";
import { BookDetails } from "#/components/books/BookDetails";
import { buttonVariants } from "#/components/ui/button";
import { formatWhen } from "#/lib/dates";
import { canRemoveItem, linkHost } from "#/lib/lists";
import type { Item, ListType, Viewer } from "#/types/api";
import { BoughtButton } from "./BoughtButton";
import { RemoveItemButton } from "./RemoveItemButton";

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
						className={cn(
							buttonVariants({ variant: "link", size: "xs" }),
							"h-auto justify-start self-start truncate px-0 text-base font-normal text-muted-foreground hover:text-foreground",
						)}
					>
						{linkHost(item.url)}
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
				canRemoveItem(viewer, item) && (
					<RemoveItemButton item={item} slug={slug} />
				)
			)}
		</li>
	);
}
