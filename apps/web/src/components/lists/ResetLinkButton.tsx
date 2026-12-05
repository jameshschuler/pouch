import { useState } from "react";
import { ConfirmDialog } from "#/components/shared/ConfirmDialog";
import { Button } from "#/components/ui/button";
import { useResetLink } from "#/hooks/useResetLink";
import type { ResettableLink } from "#/types/api";
import { resettableLinkNames } from "./list-links";

interface ResetLinkButtonProps {
	slug: string;
	link: ResettableLink;
}

export function ResetLinkButton({ slug, link }: ResetLinkButtonProps) {
	const [open, setOpen] = useState(false);
	const resetLink = useResetLink(slug);

	return (
		<ConfirmDialog
			trigger={
				<Button variant="ghost" size="sm" className="self-start">
					Reset link
				</Button>
			}
			open={open}
			onOpenChange={setOpen}
			title={`Reset the ${resettableLinkNames[link]}?`}
			description="You'll get a new link. The old one stops working."
			confirmLabel="Reset"
			pending={resetLink.isPending}
			error={resetLink.error}
			onConfirm={() =>
				resetLink.mutate(link, { onSuccess: () => setOpen(false) })
			}
		/>
	);
}
