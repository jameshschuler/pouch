import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { startFresh } from "#/lib/supabase";

export function useLogOut() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();

	return useMutation({
		mutationFn: startFresh,
		onSuccess: async () => {
			await navigate({ to: "/" });
			await queryClient.resetQueries();
		},
	});
}
