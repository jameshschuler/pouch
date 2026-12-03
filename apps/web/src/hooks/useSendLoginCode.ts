import { useMutation } from "@tanstack/react-query";
import { sendLoginCode } from "#/lib/login";

export function useSendLoginCode() {
	return useMutation({ mutationFn: sendLoginCode });
}
