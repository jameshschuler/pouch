import { useRef, useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { Textarea } from "#/components/ui/textarea";
import { useAddItem } from "#/hooks/useAddItem";
import { useUpdateItem } from "#/hooks/useUpdateItem";
import { isWebLink, nameFromLink, submitLabel } from "#/lib/lists";
import { defaultCurrency, parsePrice, priceInput } from "#/lib/money";
import type { Item } from "#/types/api";
import { PriceField } from "./PriceField";

interface ManualItemFormProps {
	slug: string;
	item?: Item;
	onDone: () => void;
}

export function ManualItemForm({ slug, item, onDone }: ManualItemFormProps) {
	const [title, setTitle] = useState(item?.title ?? "");
	const [url, setUrl] = useState(item?.url ?? "");
	const [notes, setNotes] = useState(item?.notes ?? "");
	const [price, setPrice] = useState(priceInput(item?.priceCents ?? null));
	const currency = item?.currency ?? defaultCurrency;
	const priceCents = parsePrice(price);
	const nameFromLastLink = useRef(item?.url ? nameFromLink(item.url) : "");
	const addItem = useAddItem(slug);
	const updateItem = useUpdateItem(slug);
	const save = item ? updateItem : addItem;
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
		if (trimmedTitle === "" || priceCents === undefined || save.isPending) {
			return;
		}
		const input = {
			title: trimmedTitle,
			url: url.trim(),
			notes: notes.trim(),
			titleFromLink: title === nameFromLastLink.current,
			...(priceCents !== null && { priceCents, currency }),
		};
		if (item) {
			updateItem.mutate(
				{ itemId: item.id, item: input },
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
			<PriceField
				value={price}
				currency={currency}
				invalid={priceCents === undefined}
				onChange={setPrice}
			/>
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
			{save.error && (
				<p className="text-base text-destructive">
					Couldn't save it: {save.error.message}
				</p>
			)}
			<Button
				type="submit"
				size="lg"
				disabled={
					trimmedTitle === "" || priceCents === undefined || save.isPending
				}
				className="mt-auto sm:mt-0 sm:self-end"
			>
				{submitLabel(Boolean(item), save.isPending, "Add item")}
			</Button>
		</form>
	);
}
