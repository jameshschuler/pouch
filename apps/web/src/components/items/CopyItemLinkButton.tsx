import { CheckIcon, LinkIcon, XIcon } from "lucide-react";
import { Button } from "#/components/ui/button";
import { useCopyText } from "#/hooks/useCopyText";

const copyLabels = {
	idle: "Copy link",
	copied: "Link copied",
	failed: "Couldn't copy link",
};

export function CopyItemLinkButton({ url }: { url: string }) {
	const { state, copy } = useCopyText();
	const Icon = { idle: LinkIcon, copied: CheckIcon, failed: XIcon }[state];

	return (
		<Button
			variant="ghost"
			size="icon-sm"
			title={copyLabels[state]}
			aria-label={copyLabels.idle}
			onClick={() => copy(url)}
		>
			<Icon />
			<span className="sr-only" aria-live="polite">
				{state === "idle" ? "" : copyLabels[state]}
			</span>
		</Button>
	);
}
