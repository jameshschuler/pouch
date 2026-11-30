import { Link } from "@tanstack/react-router";
import { Notice } from "#/components/shared/Notice";
import { buttonVariants } from "#/components/ui/button";

export function ListsEmptyState() {
	return (
		<Notice
			title="No lists yet"
			description="Make a list of things you'd like. Share the link, and people can mark the ones they've bought."
		>
			<Link to="/lists/new" className={buttonVariants()}>
				Create your first list
			</Link>
		</Notice>
	);
}
