import { cn } from "cn";
import { PlusIcon } from "lucide-react";
import { useState } from "react";
import { BookSearch } from "#/components/books/BookSearch";
import { ManualBookForm } from "#/components/books/ManualBookForm";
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
	const [byHand, setByHand] = useState(false);

	function handleOpenChange(next: boolean) {
		setOpen(next);
		if (!next) {
			setByHand(false);
		}
	}

	return (
		<Dialog open={open} onOpenChange={handleOpenChange}>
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
				{list.type === "anything" ? (
					<ManualItemForm
						slug={list.shareSlug}
						onAdded={() => handleOpenChange(false)}
					/>
				) : (
					<>
						<div
							className={cn(
								"flex min-h-0 flex-1 flex-col gap-4",
								byHand && "hidden",
							)}
						>
							<BookSearch slug={list.shareSlug} />
							<Button
								variant="ghost"
								size="sm"
								className="self-start"
								onClick={() => setByHand(true)}
							>
								Can't find it? Add it by hand
							</Button>
						</div>
						{byHand && (
							<ManualBookForm
								slug={list.shareSlug}
								onAdded={() => handleOpenChange(false)}
								onBack={() => setByHand(false)}
							/>
						)}
					</>
				)}
			</SheetDialogContent>
		</Dialog>
	);
}
