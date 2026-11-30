import { EllipsisIcon, LinkIcon, Trash2Icon } from "lucide-react";
import { useState } from "react";
import { EditLinkDialog } from "#/components/edit-links/EditLinkDialog";
import { Button } from "#/components/ui/button";
import {
	DropdownMenu,
	DropdownMenuContent,
	DropdownMenuItem,
	DropdownMenuSeparator,
	DropdownMenuTrigger,
} from "#/components/ui/dropdown-menu";
import type { List } from "#/types/api";
import { DeleteListDialog } from "./DeleteListDialog";

type OpenDialog = "edit-link" | "delete" | null;

export function ListActionsMenu({
	list,
	editToken,
}: {
	list: List;
	editToken: string;
}) {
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
				<DropdownMenuContent align="end" className="w-44">
					<DropdownMenuItem onClick={() => setDialog("edit-link")}>
						<LinkIcon />
						Edit link
					</DropdownMenuItem>
					<DropdownMenuSeparator />
					<DropdownMenuItem
						variant="destructive"
						onClick={() => setDialog("delete")}
					>
						<Trash2Icon />
						Delete
					</DropdownMenuItem>
				</DropdownMenuContent>
			</DropdownMenu>
			<EditLinkDialog
				editToken={editToken}
				open={dialog === "edit-link"}
				onOpenChange={closeOn}
			/>
			<DeleteListDialog
				list={list}
				open={dialog === "delete"}
				onOpenChange={closeOn}
			/>
		</>
	);
}
