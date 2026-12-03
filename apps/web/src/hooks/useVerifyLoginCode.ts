import { useMutation, useQueryClient } from "@tanstack/react-query";
import { type SentCode, verifyLoginCode } from "#/lib/login";

interface VerifyInput {
	sent: SentCode;
	code: string;
}

export function useVerifyLoginCode() {
	const queryClient = useQueryClient();

	return useMutation({
		mutationFn: ({ sent, code }: VerifyInput) => verifyLoginCode(sent, code),
		onSettled: () => queryClient.invalidateQueries(),
	});
}
