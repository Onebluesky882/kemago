import { useState } from "react";
import { File } from "expo-file-system";
import { createPresignedUrl } from "../services/upload.service";

export const useUploadFile = () => {
	const [isUploading, setIsUploading] = useState(false);
	const [progress, setProgress] = useState(0);

	const uploadFile = async (uri: string) => {
		try {
			setIsUploading(true);
			setProgress(0);

			// 1. Get file information
			const file = new File(uri);

			const filename = file.name;
			const contentType = "image/jpeg";
			const size = file.size;

			// 2. Request Presigned URL
			const { uploadUrl, fileKey, publicUrl } =
				await createPresignedUrl({
					filename,
					contentType,
					size,
				});

			// 3. Upload directly to R2
			const response = await fetch(uri);

			const blob = await response.blob();

			const uploadResponse = await fetch(uploadUrl, {
				method: "PUT",
				headers: {
					"Content-Type": contentType,
				},
				body: blob,
			});

			if (!uploadResponse.ok) {
				throw new Error("Upload to R2 failed");
			}

			setProgress(100);

			return {
				fileKey,
				publicUrl,
			};
		} catch (error) {
			console.error("Upload error:", error);
			throw error;
		} finally {
			setIsUploading(false);
		}
	};

	return {
		uploadFile,
		isUploading,
		progress,
	};
};