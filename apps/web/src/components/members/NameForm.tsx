import { useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { useSetName } from "#/hooks/useSetName";
import { maxNameLength } from "#/lib/members";

interface NameFormProps {
	id?: string;
	name: string | null;
	onSaved?: () => void;
}

export function NameForm({ id, name, onSaved }: NameFormProps) {
	const [value, setValue] = useState(name ?? "");
	const setName = useSetName();
	const trimmed = value.trim();

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (trimmed === "" || setName.isPending) {
			return;
		}
		setName.mutate(trimmed, { onSuccess: onSaved });
	}

	return (
		<form onSubmit={handleSubmit} className="flex w-full flex-col gap-2">
			<div className="flex min-w-0 gap-2">
				<Input
					id={id}
					value={value}
					onChange={(event) => setValue(event.target.value)}
					aria-label="Your name"
					placeholder="Your name"
					maxLength={maxNameLength}
					autoComplete="given-name"
					required
					className="min-w-0 flex-1"
				/>
				<Button
					type="submit"
					disabled={trimmed === "" || trimmed === name || setName.isPending}
				>
					{setName.isPending ? "Saving…" : "Save"}
				</Button>
			</div>
			{setName.error && (
				<p role="alert" className="text-base text-destructive">
					Couldn't save your name: {setName.error.message}
				</p>
			)}
		</form>
	);
}
