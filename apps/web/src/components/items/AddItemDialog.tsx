import { cn } from "cn";
import { PlusIcon } from "lucide-react";
import { useState } from "react";
import { BookSearch } from "#/components/books/BookSearch";
import { listTypes } from "#/components/lists/list-types";
import { SheetDialogContent } from "#/components/shared/SheetDialogContent";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogDescription,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "#/components/ui/dialog";
import type { List } from "#/types/api";
import { ManualItemForm } from "./ManualItemForm";

export function AddItemDialog({ list }: { list: List }) {
	const [open, setOpen] = useState(false);

	return (
		<Dialog open={open} onOpenChange={setOpen}>
			<DialogTrigger render={<Button />}>
				<PlusIcon data-icon="inline-start" />
				Add item
			</DialogTrigger>
			<SheetDialogContent
				className={cn(list.type === "books" && "sm:h-[min(40rem,85dvh)]")}
			>
				<DialogHeader className="min-w-0 pr-8">
					<DialogTitle className="truncate leading-normal">
						Add to {list.title}
					</DialogTitle>
					<DialogDescription>
						{listTypes[list.type].addDescription}
					</DialogDescription>
				</DialogHeader>
				{list.type === "books" ? (
					<BookSearch slug={list.shareSlug} />
				) : (
					<ManualItemForm
						slug={list.shareSlug}
						onAdded={() => setOpen(false)}
					/>
				)}
			</SheetDialogContent>
		</Dialog>
	);
}
