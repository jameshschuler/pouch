import { useRef, useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { RadioGroup } from "#/components/ui/radio-group";
import { useCreateList } from "#/hooks/useCreateList";
import { isListType, listTypeValues } from "#/lib/lists";
import type { ListType } from "#/types/api";
import { ListTypeOption } from "./ListTypeOption";

export function NewListForm() {
	const [title, setTitle] = useState("");
	const [type, setType] = useState<ListType>("books");
	const submitting = useRef(false);
	const createList = useCreateList();
	const trimmedTitle = title.trim();

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedTitle === "" || submitting.current) {
			return;
		}
		submitting.current = true;
		createList.mutate(
			{ title: trimmedTitle, type },
			{
				onSettled: () => {
					submitting.current = false;
				},
			},
		);
	}

	return (
		<form
			onSubmit={handleSubmit}
			className="-mx-4 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4"
		>
			<div className="flex flex-col gap-2">
				<Label htmlFor="list-title">Title</Label>
				<Input
					id="list-title"
					value={title}
					onChange={(event) => setTitle(event.target.value)}
					placeholder="Baby's first birthday"
					autoComplete="off"
					required
				/>
			</div>
			<div className="flex flex-col gap-2">
				<span id="list-type" className="text-base font-medium">
					What goes in it?
				</span>
				<RadioGroup
					aria-labelledby="list-type"
					value={type}
					onValueChange={(value) => {
						if (isListType(value)) {
							setType(value);
						}
					}}
				>
					{listTypeValues.map((listType) => (
						<ListTypeOption key={listType} type={listType} />
					))}
				</RadioGroup>
			</div>
			{createList.error && (
				<p className="text-base text-destructive">
					Couldn't create the list: {createList.error.message}
				</p>
			)}
			<Button
				type="submit"
				size="lg"
				disabled={trimmedTitle === "" || createList.isPending}
				className="mt-auto sm:mt-0 sm:self-end"
			>
				{createList.isPending ? "Creating…" : "Create list"}
			</Button>
		</form>
	);
}
