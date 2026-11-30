import { CheckIcon, CopyIcon } from "lucide-react";
import { useEffect, useState } from "react";
import { Button } from "#/components/ui/button";

const copyLabels = { idle: "Copy", copied: "Copied", failed: "Couldn't copy" };
const copyLabelResetMs = 2000;

export function CopyLinkButton({ url }: { url: string }) {
	const [copyState, setCopyState] = useState<keyof typeof copyLabels>("idle");

	useEffect(() => {
		if (copyState === "idle") {
			return;
		}
		const timeout = setTimeout(() => setCopyState("idle"), copyLabelResetMs);
		return () => clearTimeout(timeout);
	}, [copyState]);

	const copy = () =>
		Promise.resolve()
			.then(() => navigator.clipboard.writeText(url))
			.then(
				() => setCopyState("copied"),
				() => setCopyState("failed"),
			);

	return (
		<Button variant="outline" onClick={copy} aria-live="polite">
			{copyState === "copied" ? (
				<CheckIcon data-icon="inline-start" />
			) : (
				<CopyIcon data-icon="inline-start" />
			)}
			{copyLabels[copyState]}
		</Button>
	);
}
