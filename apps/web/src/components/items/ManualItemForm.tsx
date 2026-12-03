import { useRef, useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Textarea } from "#/components/ui/textarea";
import { useAddItem } from "#/hooks/useAddItem";
import { isWebLink, nameFromLink } from "#/lib/lists";

interface ManualItemFormProps {
	slug: string;
	onAdded: () => void;
}

export function ManualItemForm({ slug, onAdded }: ManualItemFormProps) {
	const [title, setTitle] = useState("");
	const [url, setUrl] = useState("");
	const [notes, setNotes] = useState("");
	const nameFromLastLink = useRef("");
	const addItem = useAddItem(slug);
	const trimmedTitle = title.trim();

	function handleUrlChange(value: string) {
		const link = value.trim();
		const name = isWebLink(link) ? nameFromLink(link) : "";
		setUrl(value);
		if (title === "" || title === nameFromLastLink.current) {
			setTitle(name);
		}
		nameFromLastLink.current = name;
	}

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedTitle === "" || addItem.isPending) {
			return;
		}
		addItem.mutate(
			{ title: trimmedTitle, url: url.trim(), notes: notes.trim() },
			{ onSuccess: onAdded },
		);
	}

	return (
		<form
			onSubmit={handleSubmit}
			className="-mx-4 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4"
		>
			<div className="flex flex-col gap-2">
				<Label htmlFor="item-url">Link (optional)</Label>
				<Input
					id="item-url"
					type="url"
					value={url}
					onChange={(event) => handleUrlChange(event.target.value)}
					placeholder="Paste a link to fill in the name"
					autoComplete="off"
				/>
			</div>
			<div className="flex flex-col gap-2">
				<Label htmlFor="item-title">Name</Label>
				<Input
					id="item-title"
					value={title}
					onChange={(event) => setTitle(event.target.value)}
					placeholder="Wooden stacking rings"
					autoComplete="off"
					required
				/>
			</div>
			<div className="flex flex-col gap-2">
				<Label htmlFor="item-notes">Note (optional)</Label>
				<Textarea
					id="item-notes"
					value={notes}
					onChange={(event) => setNotes(event.target.value)}
					placeholder="Any color but pink"
					rows={3}
				/>
			</div>
			{addItem.error && (
				<p className="text-base text-destructive">
					Couldn't add it: {addItem.error.message}
				</p>
			)}
			<Button
				type="submit"
				size="lg"
				disabled={trimmedTitle === "" || addItem.isPending}
				className="mt-auto sm:mt-0 sm:self-end"
			>
				{addItem.isPending ? "Adding…" : "Add item"}
			</Button>
		</form>
	);
}
