import { PlusIcon } from "lucide-react";
import { BookSearch } from "#/components/books/BookSearch";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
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
			<DialogContent className="inset-0 flex h-dvh max-w-none translate-x-0 translate-y-0 flex-col rounded-none pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))] sm:inset-auto sm:top-1/2 sm:left-1/2 sm:h-[min(40rem,85dvh)] sm:max-w-lg sm:-translate-x-1/2 sm:-translate-y-1/2 sm:rounded-lg sm:pb-4">
				<DialogHeader className="min-w-0 pr-8">
					<DialogTitle className="truncate leading-normal">
						Add to {listTitle}
					</DialogTitle>
					<DialogDescription>
						Search Open Library for a book by title, author or ISBN.
					</DialogDescription>
				</DialogHeader>
				<BookSearch />
			</DialogContent>
		</Dialog>
	);
}
