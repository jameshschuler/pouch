import { useEffect, useRef, useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Textarea } from "#/components/ui/textarea";
import { useAddItem } from "#/hooks/useAddItem";
import { useLinkPreview } from "#/hooks/useLinkPreview";
import { LinkPreviewStatus } from "./LinkPreviewStatus";

interface ManualItemFormProps {
	slug: string;
	onAdded: () => void;
}

export function ManualItemForm({ slug, onAdded }: ManualItemFormProps) {
	const [title, setTitle] = useState("");
	const [url, setUrl] = useState("");
	const [notes, setNotes] = useState("");
	const addItem = useAddItem(slug);
	const preview = useLinkPreview(url);
	const trimmedTitle = title.trim();
	const imageUrl = (preview.enabled && preview.data?.imageUrl) || "";

	const filled = useRef({ title: "", notes: "" });

	useEffect(() => {
		if (!preview.data) {
			return;
		}
		const { title: lastTitle, notes: lastNotes } = filled.current;
		const { title: nextTitle, description: nextNotes } = preview.data;
		setTitle((current) =>
			current === "" || current === lastTitle ? nextTitle : current,
		);
		setNotes((current) =>
			current === "" || current === lastNotes ? nextNotes : current,
		);
		filled.current = { title: nextTitle, notes: nextNotes };
	}, [preview.data]);

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedTitle === "" || addItem.isPending || preview.reading) {
			return;
		}
		addItem.mutate(
			{ title: trimmedTitle, url: url.trim(), imageUrl, notes: notes.trim() },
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
					onChange={(event) => setUrl(event.target.value)}
					placeholder="Paste a link to fill in the rest"
					autoComplete="off"
				/>
				<LinkPreviewStatus
					preview={preview.enabled ? preview.data : undefined}
					loading={preview.reading}
					failed={preview.enabled && preview.isError}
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
				<p className="text-sm text-destructive">
					Couldn't add it: {addItem.error.message}
				</p>
			)}
			<Button
				type="submit"
				size="lg"
				disabled={trimmedTitle === "" || addItem.isPending || preview.reading}
				className="mt-auto sm:mt-0 sm:self-end"
			>
				{addItem.isPending
					? "Adding…"
					: preview.reading
						? "Reading the page…"
						: "Add item"}
			</Button>
		</form>
	);
}
