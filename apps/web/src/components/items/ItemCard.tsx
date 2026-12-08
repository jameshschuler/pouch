import { cn } from "cn";
import { BookCover } from "#/components/books/BookCover";
import { BookDetails } from "#/components/books/BookDetails";
import { useNamesContext } from "#/contexts/names-context";
import { formatWhen } from "#/lib/dates";
import { canChangeItem } from "#/lib/lists";
import { addedByName } from "#/lib/members";
import type { Item, ListType, Viewer } from "#/types/api";
import { BoughtButton } from "./BoughtButton";
import { CopyItemLinkButton } from "./CopyItemLinkButton";
import { ItemActionsMenu } from "./ItemActionsMenu";
import { ItemImage } from "./ItemImage";
import { ItemSummary } from "./ItemSummary";

interface ItemCardProps {
	item: Item;
	slug: string;
	viewer: Viewer;
	listType: ListType;
}

export function ItemCard({ item, slug, viewer, listType }: ItemCardProps) {
	const bought = item.boughtAt !== null;
	const addedBy = addedByName(item, useNamesContext());

	return (
		<li
			className={cn(
				"flex min-w-0 gap-3 rounded-lg border border-border bg-card p-4",
				item.pinnedAt !== null && !bought && "border-primary",
			)}
		>
			{listType === "books" && <BookCover url={item.imageUrl ?? undefined} />}
			{listType === "anything" && <ItemImage url={item.imageUrl} />}
			<div
				className={cn(
					"flex min-w-0 flex-1 flex-col gap-0.5",
					bought && "opacity-60",
				)}
			>
				{listType === "books" ? (
					<BookDetails
						title={item.title}
						authors={item.authors}
						year={item.publishedYear}
						isbn={item.isbn}
					/>
				) : (
					<ItemSummary item={item} />
				)}
				{item.notes && (
					<p className="text-base break-words whitespace-pre-line text-muted-foreground">
						{item.notes}
					</p>
				)}
				{viewer !== "giver" && (
					<p className="text-xs break-words text-muted-foreground">
						Added {formatWhen(item.createdAt, new Date())}
						{addedBy && ` by ${addedBy}`}
					</p>
				)}
			</div>
			<div
				className={cn(
					"flex shrink-0 gap-1",
					viewer === "giver"
						? "flex-col-reverse items-end self-center"
						: "items-start",
				)}
			>
				{item.url && <CopyItemLinkButton url={item.url} />}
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
			</div>
		</li>
	);
}
