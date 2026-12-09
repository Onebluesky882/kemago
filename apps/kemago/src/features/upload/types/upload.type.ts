export type PresignRequest = {
	filename: string;
	contentType: string;
	size: number;
};

export type PresignResponse = {
	uploadUrl: string;
	fileKey: string;
	publicUrl: string;
};