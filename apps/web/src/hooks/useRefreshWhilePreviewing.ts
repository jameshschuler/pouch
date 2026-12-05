import { useQueryClient } from "@tanstack/react-query";
import { useEffect } from "react";
import { previewCheckMs, previewWaitMs } from "#/lib/lists";
import { listQuery } from "#/lib/queries";
import type { Item } from "#/types/api";

export function useRefreshWhilePreviewing(slug: string, items: Item[]) {
	const queryClient = useQueryClient();
	const pending = items
		.filter((item) => item.previewPending)
		.map((item) => item.id)
		.join(",");

	useEffect(() => {
		if (pending === "") {
			return;
		}
		const started = Date.now();
		const timer = setInterval(() => {
			if (Date.now() - started > previewWaitMs) {
				clearInterval(timer);
				return;
			}
			queryClient.invalidateQueries({
				queryKey: listQuery(slug).queryKey,
				exact: true,
			});
		}, previewCheckMs);
		return () => clearInterval(timer);
	}, [pending, slug, queryClient]);
}
