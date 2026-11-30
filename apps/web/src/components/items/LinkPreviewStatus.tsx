import { Loader2Icon } from "lucide-react";
import type { LinkPreview } from "#/types/api";
import { ItemImage } from "./ItemImage";

interface LinkPreviewStatusProps {
	preview?: LinkPreview;
	loading: boolean;
	failed: boolean;
}

export function LinkPreviewStatus({
	preview,
	loading,
	failed,
}: LinkPreviewStatusProps) {
	if (loading) {
		return (
			<output className="flex items-center gap-2 text-sm text-muted-foreground">
				<Loader2Icon className="size-4 animate-spin" aria-hidden />
				Reading the page…
			</output>
		);
	}
	if (failed) {
		return (
			<p className="text-sm text-muted-foreground">
				Couldn't read that page. Fill in the name yourself.
			</p>
		);
	}
	if (!preview?.imageUrl && !preview?.title) {
		return null;
	}
	return (
		<div className="flex min-w-0 items-center gap-3 rounded-lg bg-muted/50 p-2">
			{preview.imageUrl && <ItemImage url={preview.imageUrl} />}
			<p className="line-clamp-2 min-w-0 text-sm text-muted-foreground">
				{preview.title}
			</p>
		</div>
	);
}
