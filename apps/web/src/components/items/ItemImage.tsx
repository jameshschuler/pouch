import { GiftIcon } from "lucide-react";
import { useEffect, useRef, useState } from "react";

export function ItemImage({ url }: { url: string | null }) {
	const [failedUrl, setFailedUrl] = useState<string | null>(null);
	const image = useRef<HTMLImageElement>(null);

	// A server-rendered image can fail before React attaches onError.
	useEffect(() => {
		const img = image.current;
		if (img?.complete && img.naturalWidth === 0) {
			setFailedUrl(img.src);
		}
	}, []);

	if (!url || url === failedUrl) {
		return (
			<div className="flex size-16 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
				<GiftIcon className="size-6" aria-hidden />
			</div>
		);
	}
	return (
		<img
			ref={image}
			src={url}
			alt=""
			loading="lazy"
			width={64}
			height={64}
			onError={() => setFailedUrl(url)}
			className="size-16 shrink-0 rounded-md bg-muted object-cover"
		/>
	);
}
