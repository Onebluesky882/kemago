import { createPost } from "@/features/post/api/post.api";
import type { CreatePostInput } from "@/features/post/types/post.types";

import { AppTextInput } from "@/components/ui/AppTextInput";

import { useState } from "react";
import { ActivityIndicator, Alert, Pressable, ScrollView, TextInput, View } from "react-native";
import { AppText } from "@/components/ui/AppText";

const Index = () => {
	const [content, setContent] = useState("");
	const [isLoading, setIsLoading] = useState(false);

	const handleSubmitPost = async () => {
		const trimmedContent = content.trim();

		if (!trimmedContent) {
			return Alert.alert("Empty Post", "Please write something first.");
		}

		try {
			setIsLoading(true);

			const input: CreatePostInput = {
				content: trimmedContent,
			};

			console.log("input ", input);

			await createPost(input);

			setContent("");
			Alert.alert("Success", "Your post has been published!");
		} catch (error) {
			Alert.alert("Error", error instanceof Error ? error.message : "Something went wrong");
		} finally {
			setIsLoading(false);
		}
	};

	return (
		<ScrollView>
			{/* Header */}
			<View className="flex-row items-center justify-between border-b border-neutral-200 px-5 py-4 dark:border-neutral-800">
				<Pressable>
					<AppText className="text-base text-neutral-500">Cancel</AppText>
				</Pressable>

				<AppText className="text-lg font-bold  ">Create Post</AppText>

				<Pressable
					onPress={handleSubmitPost}
					disabled={!content.trim() || isLoading}
					className={`rounded-full px-5 py-2 ${
						content.trim() ? "bg-orange-500" : "bg-neutral-300"
					}`}
				>
					{isLoading ? (
						<ActivityIndicator color="white" size="small" />
					) : (
						<AppText className="font-semibold text-white">Post</AppText>
					)}
				</Pressable>
			</View>

			{/* User Profile */}
			<View className="flex-row items-center gap-3 px-5 py-5">
				<View className="h-12 w-12 items-center justify-center rounded-full bg-orange-100">
					<AppText className="text-lg font-bold text-orange-600">U</AppText>
				</View>

				<View>
					<AppText className="font-semibold  ">Your Name</AppText>
					<AppText className="text-xs text-neutral-500">Public</AppText>
				</View>
			</View>

			{/* Post Input */}
			<View className="flex-1 px-5">
				<AppTextInput
					value={content}
					onChangeText={setContent}
					placeholder="What's happening with your workout?"
					placeholderTextColor="#1D2227"
					multiline
					maxLength={2000}
					textAlignVertical="top"
					weight="text"
					className="min-h-48 text-black"
				/>
				<AppText className="self-end text-xs text-black">{content.length}/2000</AppText>
			</View>

			{/* Post Options */}
			<View className="border-t border-neutral-200 px-5 py-5 dark:border-neutral-800">
				<AppText className="mb-4 font-semibold text-neutral-800 dark:text-white">
					Add to your post
				</AppText>

				<View className="flex-row gap-3">
					<Pressable className="flex-1 flex-row items-center justify-center gap-2 rounded-xl bg-green-50 py-4">
						<AppText>📷</AppText>
						<AppText className="font-medium text-green-700">Photo</AppText>
					</Pressable>

					<Pressable className="flex-1 flex-row items-center justify-center gap-2 rounded-xl bg-blue-50 py-4">
						<AppText>📍</AppText>
						<AppText className="font-medium text-blue-700">Location</AppText>
					</Pressable>
				</View>
			</View>
		</ScrollView>
	);
};

export default Index;
