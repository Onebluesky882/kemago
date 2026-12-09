import { apiClient } from "@/lib/api-client";
import { PresignRequest, PresignResponse } from "../types/upload.type";
 
export function createPresignedUrl(
	input: PresignRequest,
): Promise<PresignResponse> {
	return apiClient<PresignResponse>("/api/v1/files/presign", {
		method: "POST",
		body: JSON.stringify(input),
	});
}
