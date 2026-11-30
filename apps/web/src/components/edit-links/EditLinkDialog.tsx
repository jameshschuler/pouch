import { LinkIcon } from "lucide-react";
import { Button } from "#/components/ui/button";
import {
	Dialog,
	DialogContent,
	DialogDescription,
	DialogHeader,
	DialogTitle,
	DialogTrigger,
} from "#/components/ui/dialog";
import { editLinkUrl } from "#/lib/edit-links";
import { EditLinkField } from "./EditLinkField";

export function EditLinkDialog({ editToken }: { editToken: string }) {
	return (
		<Dialog>
			<DialogTrigger
				render={<Button variant="outline" size="icon" aria-label="Edit link" />}
			>
				<LinkIcon />
			</DialogTrigger>
			<DialogContent className="sm:max-w-md">
				<DialogHeader className="pr-8">
					<DialogTitle className="leading-normal">Your edit link</DialogTitle>
					<DialogDescription>
						Open this link to edit the list on another phone or computer. It's
						just for you, not for sharing with family.
					</DialogDescription>
				</DialogHeader>
				<EditLinkField url={editLinkUrl(window.location.origin, editToken)} />
			</DialogContent>
		</Dialog>
	);
}
