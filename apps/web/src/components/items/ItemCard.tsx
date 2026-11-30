import { cn } from "cn";
import { BookCover } from "#/components/books/BookCover";
import { BookDetails } from "#/components/books/BookDetails";
import { buttonVariants } from "#/components/ui/button";
import { linkHost } from "#/lib/lists";
import type { Item } from "#/types/api";
import { ItemImage } from "./ItemImage";
import { RemoveItemButton } from "./RemoveItemButton";

interface ItemCardProps {
	item: Item;
	slug: string;
}

export function ItemCard({ item, slug }: ItemCardProps) {
	return (
		<li className="flex min-w-0 gap-3 rounded-lg border border-border p-3">
			{item.source === "openlibrary" ? (
				<BookCover url={item.imageUrl ?? undefined} />
			) : (
				item.imageUrl && <ItemImage url={item.imageUrl} />
			)}
			<div className="flex min-w-0 flex-1 flex-col gap-0.5">
				<BookDetails
					title={item.title}
					authors={item.authors}
					year={item.publishedYear}
				/>
				{item.url && (
					<a
						href={item.url}
						target="_blank"
						rel="noopener noreferrer"
						className={cn(
							buttonVariants({ variant: "link", size: "xs" }),
							"h-auto justify-start self-start truncate px-0 text-sm font-normal text-muted-foreground hover:text-foreground",
						)}
					>
						{linkHost(item.url)}
					</a>
				)}
				{item.notes && (
					<p className="text-sm break-words whitespace-pre-line text-muted-foreground">
						{item.notes}
					</p>
				)}
			</div>
			<RemoveItemButton item={item} slug={slug} />
		</li>
	);
}
