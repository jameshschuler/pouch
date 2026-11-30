import { cn } from "cn";
import { PlusIcon } from "lucide-react";
import { useState } from "react";
import { BookSearch } from "#/components/books/BookSearch";
import { SheetDialogContent } from "#/components/shared/SheetDialogContent";
import { Button } from "#/components/ui/button";
import {
	Dialog,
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
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">Add item</DialogTitle>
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
