export function BookCover({ url }: { url?: string }) {
	if (!url) {
		return <div className="h-18 w-12 shrink-0 rounded-sm bg-muted" />;
	}
	return (
		<img
			src={url}
			alt=""
			loading="lazy"
			width={48}
			height={72}
			className="h-18 w-12 shrink-0 rounded-sm bg-muted object-cover"
		/>
	);
}
