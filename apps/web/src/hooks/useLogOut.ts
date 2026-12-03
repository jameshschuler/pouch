import { useMutation, useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import { ensureSession, supabase } from "#/lib/supabase";

export function useLogOut() {
	const queryClient = useQueryClient();
	const navigate = useNavigate();

	return useMutation({
		mutationFn: async () => {
			const { error } = await supabase.auth.signOut({ scope: "local" });
			if (error) {
				throw error;
			}
			await ensureSession();
		},
		onSuccess: async () => {
			await navigate({ to: "/" });
			await queryClient.resetQueries();
		},
	});
}
