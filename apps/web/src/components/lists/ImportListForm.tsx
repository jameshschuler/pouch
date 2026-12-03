import { useRef, useState } from "react";
import { Button } from "#/components/ui/button";
import { Input } from "#/components/ui/input";
import { Label } from "#/components/ui/label";
import { RadioGroup } from "#/components/ui/radio-group";
import { useImportList } from "#/hooks/useImportList";
import {
	formatItemCount,
	isListType,
	listTypeValues,
	maxListTitleLength,
} from "#/lib/lists";
import {
	guessListType,
	type ImportRow,
	importItems,
	readImportCsv,
} from "#/lib/transfer";
import type { ListType } from "#/types/api";
import { ListTypeOption } from "./ListTypeOption";

export function ImportListForm() {
	const [rows, setRows] = useState<ImportRow[] | null>(null);
	const [fileError, setFileError] = useState("");
	const [title, setTitle] = useState("");
	const [type, setType] = useState<ListType>("books");
	const importList = useImportList();
	const latestFile = useRef<File | null>(null);
	const trimmedTitle = title.trim();

	async function handleFile(file: File | undefined) {
		latestFile.current = file ?? null;
		if (!file) {
			return;
		}
		try {
			const parsed = readImportCsv(await file.text());
			if (latestFile.current !== file) {
				return;
			}
			setRows(parsed);
			setType(guessListType(parsed));
			setTitle(file.name.replace(/\.csv$/i, "").slice(0, maxListTitleLength));
			setFileError("");
		} catch (error) {
			if (latestFile.current !== file) {
				return;
			}
			setRows(null);
			setFileError(error instanceof Error ? error.message : String(error));
		}
	}

	function handleSubmit(event: React.FormEvent<HTMLFormElement>) {
		event.preventDefault();
		if (!rows || trimmedTitle === "" || importList.isPending) {
			return;
		}
		importList.mutate({
			title: trimmedTitle,
			type,
			items: importItems(rows, type),
		});
	}

	return (
		<form
			onSubmit={handleSubmit}
			className="-mx-4 flex min-h-0 flex-1 flex-col gap-4 overflow-y-auto px-4"
		>
			<div className="flex flex-col gap-2">
				<Label htmlFor="import-file">CSV file</Label>
				<Input
					id="import-file"
					type="file"
					accept=".csv,text/csv"
					onChange={(event) => handleFile(event.target.files?.[0])}
				/>
				{fileError && (
					<p role="alert" className="text-base text-destructive">
						{fileError}
					</p>
				)}
				{rows && (
					<p className="text-base text-muted-foreground tabular-nums">
						{formatItemCount(rows.length)} found
					</p>
				)}
			</div>
			{rows && (
				<>
					<div className="flex flex-col gap-2">
						<Label htmlFor="import-title">Title</Label>
						<Input
							id="import-title"
							value={title}
							onChange={(event) => setTitle(event.target.value)}
							maxLength={maxListTitleLength}
							autoComplete="off"
							required
						/>
					</div>
					<div className="flex flex-col gap-2">
						<span id="import-type" className="text-base font-medium">
							What goes in it?
						</span>
						<RadioGroup
							aria-labelledby="import-type"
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
				</>
			)}
			{importList.error && (
				<p role="alert" className="text-base text-destructive">
					Couldn't import it: {importList.error.message}
				</p>
			)}
			<Button
				type="submit"
				size="lg"
				disabled={!rows || trimmedTitle === "" || importList.isPending}
				className="mt-auto sm:mt-0 sm:self-end"
			>
				{importList.isPending ? "Importing…" : "Import list"}
			</Button>
		</form>
	);
}
