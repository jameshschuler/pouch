export function ItemImage({ url }: { url: string }) {
	return (
		<img
			src={url}
			alt=""
			loading="lazy"
			width={64}
			height={64}
			referrerPolicy="no-referrer"
			className="size-16 shrink-0 rounded-sm bg-muted object-cover"
		/>
	);
}
