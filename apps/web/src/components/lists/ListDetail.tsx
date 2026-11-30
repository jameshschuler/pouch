import { Link } from "@tanstack/react-router";
import { cn } from "cn";
import { ChevronLeftIcon } from "lucide-react";
import { EditLinkDialog } from "#/components/edit-links/EditLinkDialog";
import { AddItemDialog } from "#/components/items/AddItemDialog";
import { ItemList } from "#/components/items/ItemList";
import { buttonVariants } from "#/components/ui/button";
import { DeleteListButton } from "./DeleteListButton";
import { ListGate } from "./ListGate";
import { ShareButton } from "./ShareButton";

export function ListDetail({ slug }: { slug: string }) {
	return (
		<ListGate slug={slug}>
			{(list) => (
				<section className="flex flex-col gap-4">
					<Link
						to="/"
						className={cn(
							buttonVariants({ variant: "ghost", size: "sm" }),
							"-mb-2 -ml-2 self-start text-muted-foreground",
						)}
					>
						<ChevronLeftIcon data-icon="inline-start" />
						Your lists
					</Link>
					<div className="flex min-w-0 flex-wrap items-center justify-between gap-3">
						<h1 className="min-w-0 flex-1 basis-48 truncate text-lg font-semibold">
							{list.title}
						</h1>
						<div className="flex flex-wrap items-center gap-2">
							<AddItemDialog list={list} />
							<ShareButton slug={list.shareSlug} />
							<EditLinkDialog editToken={list.editToken} />
							<DeleteListButton list={list} />
						</div>
					</div>
					<ItemList items={list.items} slug={list.shareSlug} view="owner" />
				</section>
			)}
		</ListGate>
	);
}
