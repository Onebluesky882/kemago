import { expoClient } from "@better-auth/expo/client";
import { createAuthClient } from "better-auth/react";
import * as SecureStore from "expo-secure-store";
import { jwtClient } from "better-auth/client/plugins";

export const authClient = createAuthClient({
	baseURL: "http://192.168.1.35:3000", // Base URL of your Better Auth backend.
	plugins: [
		jwtClient(),
		expoClient({
			scheme: "kemago",
			storagePrefix: "kemago",
			storage: SecureStore,
		}),
	],
});
