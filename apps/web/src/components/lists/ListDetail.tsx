import { Link } from "@tanstack/react-router";
import { cn } from "cn";
import { ChevronLeftIcon } from "lucide-react";
import { AddItemDialog } from "#/components/items/AddItemDialog";
import { ItemList } from "#/components/items/ItemList";
import { buttonVariants } from "#/components/ui/button";
import { ListActionsMenu } from "./ListActionsMenu";
import { ListGate } from "./ListGate";
import { ShareDialog } from "./ShareDialog";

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
							<ShareDialog list={list} />
							{list.editToken && (
								<ListActionsMenu list={list} editToken={list.editToken} />
							)}
						</div>
					</div>
					<ItemList
						items={list.items}
						slug={list.shareSlug}
						viewer={list.role}
						listType={list.type}
					/>
				</section>
			)}
		</ListGate>
	);
}
