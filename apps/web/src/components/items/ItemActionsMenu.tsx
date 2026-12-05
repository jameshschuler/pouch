import {
	CheckIcon,
	EllipsisIcon,
	PencilIcon,
	PinIcon,
	PinOffIcon,
	RotateCcwIcon,
	Trash2Icon,
} from "lucide-react";
import { useState } from "react";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { usePinItem } from "#/hooks/usePinItem";
import { useSetBought } from "#/hooks/useSetBought";
import type { Item, ListType } from "#/types/api";
import { EditItemDialog } from "./EditItemDialog";
import { RemoveItemDialog } from "./RemoveItemDialog";

interface ItemActionsMenuProps {
	item: Item;
	slug: string;
	listType: ListType;
	canChange: boolean;
}

type OpenDialog = "edit" | "remove" | null;

export function ItemActionsMenu({
	item,
	slug,
	listType,
	canChange,
}: ItemActionsMenuProps) {
	const [dialog, setDialog] = useState<OpenDialog>(null);
	const setBought = useSetBought(slug);
	const pinItem = usePinItem(slug);
	const bought = item.boughtAt !== null;
	const pinned = item.pinnedAt !== null;
	const closeOn = (open: boolean) => {
		if (!open) {
			setDialog(null);
		}
	};

	return (
		<div className="flex shrink-0 flex-col items-end gap-1">
			<DropdownMenu>
				<DropdownMenuTrigger
					render={
						<Button
							variant="ghost"
							size="icon-sm"
							aria-label={`Options for ${item.title}`}
						/>
					}
				>
					<EllipsisIcon />
				</DropdownMenuTrigger>
				<DropdownMenuContent align="end" className="w-52">
					<DropdownMenuItem
						disabled={setBought.isPending}
						onClick={() =>
							setBought.mutate({ itemId: item.id, bought: !bought })
						}
					>
						{bought ? (
							<RotateCcwIcon className="text-muted-foreground" />
						) : (
							<CheckIcon className="text-muted-foreground" />
						)}
						{bought ? "Mark as not bought" : "Mark as bought"}
					</DropdownMenuItem>
					{canChange && !bought && (
						<DropdownMenuItem
							disabled={pinItem.isPending}
							onClick={() =>
								pinItem.mutate({ itemId: item.id, pinned: !pinned })
							}
						>
							{pinned ? (
								<PinOffIcon className="text-muted-foreground" />
							) : (
								<PinIcon className="text-muted-foreground" />
							)}
							{pinned ? "Unpin" : "Pin to top"}
						</DropdownMenuItem>
					)}
					{canChange && item.source === "manual" && (
						<DropdownMenuItem onClick={() => setDialog("edit")}>
							<PencilIcon className="text-muted-foreground" />
							Edit
						</DropdownMenuItem>
					)}
					{canChange && (
						<DropdownMenuItem
							variant="destructive"
							onClick={() => setDialog("remove")}
						>
							<Trash2Icon />
							Remove
						</DropdownMenuItem>
					)}
				</DropdownMenuContent>
			</DropdownMenu>
			{(setBought.error || pinItem.error) && (
				<p role="alert" className="text-xs text-destructive">
					Couldn't save
				</p>
			)}
			{dialog === "edit" && (
				<EditItemDialog
					item={item}
					slug={slug}
					listType={listType}
					onOpenChange={closeOn}
				/>
			)}
			{dialog === "remove" && (
				<RemoveItemDialog item={item} slug={slug} open onOpenChange={closeOn} />
			)}
		</div>
	);
}
