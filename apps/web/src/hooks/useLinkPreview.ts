import { useQuery } from "@tanstack/react-query";
import { useDebouncedValue } from "#/hooks/useDebouncedValue";
import { isWebLink } from "#/lib/lists";
import { linkPreviewQuery } from "#/lib/queries";

const typingPauseMs = 500;

export function useLinkPreview(link: string) {
	const settledLink = useDebouncedValue(link.trim(), typingPauseMs);
	const typed = link.trim();
	const enabled = isWebLink(settledLink) && settledLink === typed;
	const query = useQuery({ ...linkPreviewQuery(settledLink), enabled });
	const reading =
		isWebLink(typed) && (settledLink !== typed || query.isFetching);
	return { ...query, enabled, reading };
}
