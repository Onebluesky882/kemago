import { apiClient } from "@/lib/api-client";
import type { CreatePostInput, Post } from "../types/post.types";

export function createPost(input: CreatePostInput): Promise<Post> {
	return apiClient<Post>("/api/v1/posts", {
		method: "POST",
		body: JSON.stringify(input),
	});
}
