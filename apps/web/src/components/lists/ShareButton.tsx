import { CheckIcon, Share2Icon } from "lucide-react";
import { useEffect, useState } from "react";
import { Button } from "#/components/ui/button";
import { shareLinkUrl } from "#/lib/share";

const labels = { idle: "Share", copied: "Copied", failed: "Couldn't copy" };
const labelResetMs = 2000;

export function ShareButton({ slug }: { slug: string }) {
	const [state, setState] = useState<keyof typeof labels>("idle");

	useEffect(() => {
		if (state === "idle") {
			return;
		}
		const timeout = setTimeout(() => setState("idle"), labelResetMs);
		return () => clearTimeout(timeout);
	}, [state]);

	function copy() {
		const url = shareLinkUrl(window.location.origin, slug);
		Promise.resolve()
			.then(() => navigator.clipboard.writeText(url))
			.then(
				() => setState("copied"),
				() => setState("failed"),
			);
	}

	return (
		<Button variant="outline" onClick={copy} aria-live="polite">
			{state === "copied" ? (
				<CheckIcon data-icon="inline-start" />
			) : (
				<Share2Icon data-icon="inline-start" />
			)}
			{labels[state]}
		</Button>
	);
}
