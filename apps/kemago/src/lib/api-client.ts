import { authClient } from "./auth-client";
//EXPO_PUBLIC_API_URL
const API_URL = "http://192.168.1.35:8080";

export async function apiClient<T>(endpoint: string, options?: RequestInit): Promise<T> {
	const { data, error } = await authClient.token();
	if (error || !data?.token) {
		throw new Error("Authentication required");
	}
	const response = await fetch(`${API_URL}${endpoint}`, {
		...options,
		headers: {
			Accept: "application/json",
			"Content-Type": "application/json",
			Authorization: `Bearer ${data.token}`,
			...options?.headers,
		},
	});

	if (!response.ok) {
		throw new Error(`API Error: ${response.status}`);
	}
	if (response.status === 204) {
		return undefined as T;
	}
	return response.json();
}
