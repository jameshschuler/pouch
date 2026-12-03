import { useMutation, useQueryClient } from "@tanstack/react-query";
import { moveLists } from "#/lib/login";

export function useMoveLists() {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: moveLists,
		onSettled: () => queryClient.invalidateQueries(),
	});
}
