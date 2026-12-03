import { useState } from "react";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogHeader,
	DialogTitle,
} from "#/components/ui/dialog";
import { Input } from "#/components/ui/input";
import { useRenameList } from "#/hooks/useRenameList";
import { maxListTitleLength } from "#/lib/lists";
import type { List } from "#/types/api";

interface RenameListDialogProps {
	list: List;
	onOpenChange: (open: boolean) => void;
}

export function RenameListDialog({
	list,
	onOpenChange,
}: RenameListDialogProps) {
	const [title, setTitle] = useState(list.title);
	const renameList = useRenameList(list.shareSlug);
	const trimmedTitle = title.trim();

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedTitle === "" || renameList.isPending) {
			return;
		}
		renameList.mutate(trimmedTitle, { onSuccess: () => onOpenChange(false) });
	}

	return (
		<Dialog open onOpenChange={onOpenChange}>
			<DialogContent className="sm:max-w-md">
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">Rename</DialogTitle>
				</DialogHeader>
				<form onSubmit={handleSubmit} className="flex flex-col gap-4">
					<Input
						value={title}
						onChange={(event) => setTitle(event.target.value)}
						aria-label="Title"
						maxLength={maxListTitleLength}
						autoComplete="off"
						required
					/>
					{renameList.error && (
						<p className="text-base text-destructive">
							Couldn't rename the list: {renameList.error.message}
						</p>
					)}
					<Button
						type="submit"
						disabled={
							trimmedTitle === "" ||
							trimmedTitle === list.title ||
							renameList.isPending
						}
						className="sm:self-end"
					>
						{renameList.isPending ? "Saving…" : "Save"}
					</Button>
				</form>
			</DialogContent>
		</Dialog>
	);
}
