import { Link } from "@tanstack/react-router";
import { Notice } from "#/components/shared/Notice";
import { Button, buttonVariants } from "#/components/ui/button";

export function SaveListsNotice({ onDismiss }: { onDismiss: () => void }) {
	return (
		<Notice
			title="Log in so you don't lose your lists"
			description="Right now they're saved only in this browser."
		>
			<div className="flex gap-2">
				<Link to="/login" className={buttonVariants({ size: "sm" })}>
					Log in
				</Link>
				<Button variant="ghost" size="sm" onClick={onDismiss}>
					Not now
				</Button>
			</div>
		</Notice>
	);
}
