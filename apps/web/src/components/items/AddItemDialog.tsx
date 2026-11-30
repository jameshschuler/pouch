import { PlusIcon } from "lucide-react";
import { BookSearch } from "#/components/books/BookSearch";
import { SheetDialogContent } from "#/components/shared/SheetDialogContent";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogDescription,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "#/components/ui/dialog";

export function AddItemDialog({ listTitle }: { listTitle: string }) {
	return (
		<Dialog>
			<DialogTrigger render={<Button />}>
				<PlusIcon data-icon="inline-start" />
				Add item
			</DialogTrigger>
			<SheetDialogContent className="sm:h-[min(40rem,85dvh)]">
				<DialogHeader className="min-w-0 pr-8">
					<DialogTitle className="truncate leading-normal">
						Add to {listTitle}
					</DialogTitle>
					<DialogDescription>
						Search Open Library for a book by title, author or ISBN.
					</DialogDescription>
				</DialogHeader>
				<BookSearch />
			</SheetDialogContent>
		</Dialog>
	);
}
