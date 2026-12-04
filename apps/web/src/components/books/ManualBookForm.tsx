import { useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { useAddItem } from "#/hooks/useAddItem";
import { useUpdateItem } from "#/hooks/useUpdateItem";
import { parseAuthors, submitLabel } from "#/lib/lists";
import type { Item, NewBookItem } from "#/types/api";

interface ManualBookFormProps {
	slug: string;
	item?: Item;
	onDone: () => void;
	onBack?: () => void;
}

export function ManualBookForm({
	slug,
	item,
	onDone,
	onBack,
}: ManualBookFormProps) {
	const [title, setTitle] = useState(item?.title ?? "");
	const [author, setAuthor] = useState(item?.authors.join(", ") ?? "");
	const [isbn, setIsbn] = useState(item?.isbn ?? "");
	const addItem = useAddItem(slug);
	const updateItem = useUpdateItem(slug);
	const save = item ? updateItem : addItem;
	const trimmedTitle = title.trim();

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedTitle === "" || save.isPending) {
			return;
		}
		const input: NewBookItem = {
			title: trimmedTitle,
			authors: parseAuthors(author),
			isbn: isbn.trim() || undefined,
		};
		if (item) {
			updateItem.mutate(
				{
					itemId: item.id,
					item: {
						...input,
						publishedYear: item.publishedYear ?? undefined,
						notes: item.notes ?? undefined,
					},
				},
				{ onSuccess: onDone },
			);
		} else {
			addItem.mutate(input, { onSuccess: onDone });
		}
	}

	return (
		<form
			onSubmit={handleSubmit}
			className="-mx-4 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4"
		>
			<div className="flex flex-col gap-2">
				<Label htmlFor="book-title">Title</Label>
				<Input
					id="book-title"
					value={title}
					onChange={(event) => setTitle(event.target.value)}
					placeholder="Goodnight Moon"
					autoComplete="off"
					required
				/>
			</div>
			<div className="flex flex-col gap-2">
				<Label htmlFor="book-author">Author (optional)</Label>
				<Input
					id="book-author"
					value={author}
					onChange={(event) => setAuthor(event.target.value)}
					placeholder="Margaret Wise Brown"
					autoComplete="off"
				/>
			</div>
			<div className="flex flex-col gap-2">
				<Label htmlFor="book-isbn">ISBN (optional)</Label>
				<Input
					id="book-isbn"
					value={isbn}
					onChange={(event) => setIsbn(event.target.value)}
					placeholder="978-0-06-443017-3"
					inputMode="numeric"
					autoComplete="off"
				/>
			</div>
			{save.error && (
				<p className="text-base text-destructive">
					Couldn't save it: {save.error.message}
				</p>
			)}
			<div className="mt-auto flex flex-col-reverse gap-2 sm:mt-0 sm:flex-row sm:justify-end">
				{onBack && (
					<Button type="button" variant="ghost" size="lg" onClick={onBack}>
						Back to search
					</Button>
				)}
				<Button
					type="submit"
					size="lg"
					disabled={trimmedTitle === "" || save.isPending}
				>
					{submitLabel(Boolean(item), save.isPending, "Add book")}
				</Button>
			</div>
		</form>
	);
}
