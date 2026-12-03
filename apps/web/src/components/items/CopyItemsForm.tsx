import { useState } from "react";
import { Button } from "#/components/ui/button";
import { Checkbox } from "#/components/ui/checkbox";
import { Label } from "#/components/ui/label";
import {
	Select,
	SelectContent,
	SelectItem,
	SelectTrigger,
	SelectValue,
} from "#/components/ui/select";
import { useCopyItems } from "#/hooks/useCopyItems";
import { formatItemCount } from "#/lib/lists";
import type { List } from "#/types/api";

interface CopyItemsFormProps {
	list: List;
	targets: { value: string; label: string }[];
	onCopied: (copied: number, total: number) => void;
}

export function CopyItemsForm({ list, targets, onCopied }: CopyItemsFormProps) {
	const [selected, setSelected] = useState<string[]>(() =>
		list.items.map((item) => item.id),
	);
	const [toList, setToList] = useState<string | null>(null);
	const copyItems = useCopyItems(list.shareSlug);

	function toggle(itemId: string, checked: boolean) {
		setSelected((current) =>
			checked ? [...current, itemId] : current.filter((id) => id !== itemId),
		);
	}

	function copy() {
		if (!toList) {
			return;
		}
		copyItems.mutate(
			{ itemIds: selected, toList },
			{ onSuccess: ({ copied }) => onCopied(copied, selected.length) },
		);
	}

	return (
		<>
			<div className="flex flex-col gap-2">
				<Label id="copy-to">Copy to</Label>
				<Select items={targets} value={toList} onValueChange={setToList}>
					<SelectTrigger aria-labelledby="copy-to" className="w-full">
						<SelectValue placeholder="Pick a list" />
					</SelectTrigger>
					<SelectContent>
						{targets.map((target) => (
							<SelectItem key={target.value} value={target.value}>
								{target.label}
							</SelectItem>
						))}
					</SelectContent>
				</Select>
			</div>
			<ul
				aria-label="Items to copy"
				className="-mx-4 flex min-h-0 flex-1 flex-col gap-1 overflow-y-auto px-4"
			>
				{list.items.map((item) => (
					<li key={item.id}>
						<Label className="flex min-w-0 items-center gap-3 py-1.5 font-normal">
							<Checkbox
								checked={selected.includes(item.id)}
								onCheckedChange={(checked) => toggle(item.id, checked)}
							/>
							<span className="truncate">{item.title}</span>
						</Label>
					</li>
				))}
			</ul>
			{copyItems.error && (
				<p role="alert" className="text-base text-destructive">
					Couldn't copy: {copyItems.error.message}
				</p>
			)}
			<Button
				size="lg"
				disabled={!toList || selected.length === 0 || copyItems.isPending}
				onClick={copy}
				className="sm:self-end"
			>
				{copyItems.isPending
					? "Copying…"
					: `Copy ${formatItemCount(selected.length)}`}
			</Button>
		</>
	);
}
