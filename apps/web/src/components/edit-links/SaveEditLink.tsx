import { useState } from "react";
import { Notice } from "#/components/shared/Notice";
import { Button } from "#/components/ui/button";
import {
	editLinkUrl,
	isEditLinkSaved,
	markEditLinkSaved,
} from "#/lib/edit-links";
import { EditLinkField } from "./EditLinkField";

interface SaveEditLinkProps {
	listId: string;
	editToken: string;
}

export function SaveEditLink({ listId, editToken }: SaveEditLinkProps) {
	const [saved, setSaved] = useState(() =>
		isEditLinkSaved(localStorage, listId),
	);
	const url = editLinkUrl(window.location.origin, editToken);

	const markSaved = () => {
		markEditLinkSaved(localStorage, listId);
		setSaved(true);
	};

	if (saved) {
		return (
			<div className="flex min-w-0 flex-col gap-1.5">
				<p className="text-sm text-muted-foreground">Your edit link</p>
				<EditLinkField url={url} />
			</div>
		);
	}

	return (
		<Notice
			title="Save your edit link"
			description="This list lives in this browser. Use this link to edit it on another phone or computer. It's just for you, not for sharing with family."
		>
			<EditLinkField url={url} />
			<Button variant="ghost" size="sm" onClick={markSaved}>
				I've saved it
			</Button>
		</Notice>
	);
}
