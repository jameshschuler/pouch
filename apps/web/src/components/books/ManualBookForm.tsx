import { useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { useAddItem } from "#/hooks/useAddItem";

interface ManualBookFormProps {
	slug: string;
	onAdded: () => void;
	onBack: () => void;
}

export function ManualBookForm({ slug, onAdded, onBack }: ManualBookFormProps) {
	const [title, setTitle] = useState("");
	const [author, setAuthor] = useState("");
	const [isbn, setIsbn] = useState("");
	const addItem = useAddItem(slug);
	const trimmedTitle = title.trim();

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedTitle === "" || addItem.isPending) {
			return;
		}
		const trimmedAuthor = author.trim();
		addItem.mutate(
			{
				title: trimmedTitle,
				authors: trimmedAuthor ? [trimmedAuthor] : [],
				isbn: isbn.trim() || undefined,
			},
			{ onSuccess: onAdded },
		);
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
			{addItem.error && (
				<p className="text-base text-destructive">
					Couldn't add it: {addItem.error.message}
				</p>
			)}
			<div className="mt-auto flex flex-col-reverse gap-2 sm:mt-0 sm:flex-row sm:justify-end">
				<Button type="button" variant="ghost" size="lg" onClick={onBack}>
					Back to search
				</Button>
				<Button
					type="submit"
					size="lg"
					disabled={trimmedTitle === "" || addItem.isPending}
				>
					{addItem.isPending ? "Adding…" : "Add book"}
				</Button>
			</div>
		</form>
	);
}
