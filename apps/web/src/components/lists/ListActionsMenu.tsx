import {
	CopyIcon,
	DownloadIcon,
	EllipsisIcon,
	PencilIcon,
	SmartphoneIcon,
	Trash2Icon,
} from "lucide-react";
import { useState } from "react";
import { EditLinkDialog } from "#/components/edit-links/EditLinkDialog";
import { CopyItemsDialog } from "#/components/items/CopyItemsDialog";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import { downloadText } from "#/lib/download";
import { csvFileName, itemsToCsv } from "#/lib/transfer";
import type { List } from "#/types/api";
import { DeleteListDialog } from "./DeleteListDialog";
import { RenameListDialog } from "./RenameListDialog";

type OpenDialog = "rename" | "edit-link" | "copy" | "delete" | null;

export function ListActionsMenu({ list }: { list: List }) {
	const [dialog, setDialog] = useState<OpenDialog>(null);
	const closeOn = (open: boolean) => {
		if (!open) {
			setDialog(null);
		}
	};

	return (
		<>
			<DropdownMenu>
				<DropdownMenuTrigger
					render={
						<Button variant="outline" size="icon" aria-label="List options" />
					}
				>
					<EllipsisIcon />
				</DropdownMenuTrigger>
				<DropdownMenuContent align="end" className="w-64">
					{list.role === "owner" && (
						<DropdownMenuItem onClick={() => setDialog("rename")}>
							<PencilIcon className="text-muted-foreground" />
							Rename
						</DropdownMenuItem>
					)}
					<DropdownMenuItem
						onClick={() =>
							downloadText(
								csvFileName(list.title),
								itemsToCsv(list.items),
								"text/csv",
							)
						}
					>
						<DownloadIcon className="text-muted-foreground" />
						Export
					</DropdownMenuItem>
					<DropdownMenuItem
						disabled={list.items.length === 0}
						onClick={() => setDialog("copy")}
					>
						<CopyIcon className="text-muted-foreground" />
						Copy
					</DropdownMenuItem>
					{list.editToken && (
						<DropdownMenuItem onClick={() => setDialog("edit-link")}>
							<SmartphoneIcon className="text-muted-foreground" />
							Open on another device
						</DropdownMenuItem>
					)}
					{list.role === "owner" && (
						<>
							<DropdownMenuSeparator />
							<DropdownMenuItem
								variant="destructive"
								onClick={() => setDialog("delete")}
							>
								<Trash2Icon />
								Delete
							</DropdownMenuItem>
						</>
					)}
				</DropdownMenuContent>
			</DropdownMenu>
			{list.editToken && (
				<EditLinkDialog
					slug={list.shareSlug}
					editToken={list.editToken}
					open={dialog === "edit-link"}
					onOpenChange={closeOn}
				/>
			)}
			{dialog === "rename" && (
				<RenameListDialog list={list} onOpenChange={closeOn} />
			)}
			{dialog === "copy" && (
				<CopyItemsDialog list={list} open onOpenChange={closeOn} />
			)}
			<DeleteListDialog
				list={list}
				open={dialog === "delete"}
				onOpenChange={closeOn}
			/>
		</>
	);
}
