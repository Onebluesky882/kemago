export type Post = {
	id: string;
	userId: string;
	content: string | null;
	createdAt: string;
	updatedAt: string;
};

export type CreatePostInput = {
	content: string;
};
