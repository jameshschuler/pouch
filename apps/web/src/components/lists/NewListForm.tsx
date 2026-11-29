import { useNavigate } from "@tanstack/react-router";
import { useRef, useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { useCreateList } from "#/hooks/useCreateList";

export function NewListForm() {
	const [title, setTitle] = useState("");
	const submitting = useRef(false);
	const createList = useCreateList();
	const navigate = useNavigate();
	const trimmedTitle = title.trim();

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmedTitle === "" || submitting.current) {
			return;
		}
		submitting.current = true;
		createList.mutate(
			{ title: trimmedTitle },
			{
				onSuccess: (list) =>
					navigate({ to: "/lists/$listId", params: { listId: list.id } }),
				onSettled: () => {
					submitting.current = false;
				},
			},
		);
	}

	return (
		<form onSubmit={handleSubmit} className="flex flex-col gap-4">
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
			{createList.error && (
				<p className="text-sm text-destructive">
					Couldn't create the list: {createList.error.message}
				</p>
			)}
			<Button
				type="submit"
				size="lg"
				disabled={trimmedTitle === "" || createList.isPending}
				className="sm:self-start"
			>
				{createList.isPending ? "Creating…" : "Create list"}
			</Button>
		</form>
	);
}
