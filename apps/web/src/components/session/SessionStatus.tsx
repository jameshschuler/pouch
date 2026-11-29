import { useQuery } from "@tanstack/react-query";
import { meQuery } from "#/lib/queries";

export function SessionStatus() {
	const { data, error, isPending } = useQuery(meQuery);

	if (isPending) {
		return (
			<p className="text-sm text-muted-foreground">Starting your session…</p>
		);
	}
	if (error) {
		return (
			<p className="text-sm text-destructive">
				Couldn't start your session: {error.message}
			</p>
		);
	}
	return (
		<p className="min-w-0 truncate text-sm text-muted-foreground">
			{data.anonymous ? "Guest session" : "Signed in"} ·{" "}
			<span className="font-mono">{data.id}</span>
		</p>
	);
}
