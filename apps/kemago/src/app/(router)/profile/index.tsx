import { useFocusEffect, useRouter } from "expo-router";
import { useCallback, useEffect, useState } from "react";
import { ActivityIndicator, Pressable, ScrollView, View } from "react-native";
import { authClient } from "@/lib/auth-client";
import { AppText } from "@/components/ui/AppText";
import type { User } from "@/types/user-auth";
import AuthRequiredModal from "@/features/auth/AuthRequiredModal";

const index = () => {
	const router = useRouter();
	const [loading, setLoading] = useState(false);
	const [authRequiredModal, setAuthRequiredModal] = useState(false);
	const [user, setUser] = useState<User | null>(null);

	useEffect(() => {
		const getUser = async () => {
			try {
				const res = await authClient.getSession();
				if (res.data?.user) {
					setUser(res.data?.user);
				}
			} catch (error) {
				console.error("Get session error:", error);
			} finally {
				setLoading(false);
			}
		};
		getUser();
	}, []);

	const handleSignOut = async () => {
		try {
			await authClient.signOut();
			setUser(null);
			router.replace("/");
		} catch (error) {
			console.error("Sign out failed:", error);
		}
	};
	useFocusEffect(
		useCallback(() => {
			let isMounted = true;
			const checkAuth = async () => {
				try {
					const result = await authClient.getSession();

					if (!isMounted) return;

					if (!result.data) {
						setAuthRequiredModal(true);
					}
				} catch (error) {
					console.error("Auth Error:", error);
				} finally {
					if (isMounted) {
						setLoading(false);
					}
				}
			};
			checkAuth();
			return () => {
				isMounted = false;
			};
		}, []),
	);
	if (loading) {
		return <ActivityIndicator className="flex-1" />;
	}

	return (
		<ScrollView
			contentContainerStyle={{
				flex: 1,
				justifyContent: "center",
				alignItems: "center",
			}}
		>
			<View>
				<AppText>{user?.name}</AppText>
				<AppText>hello</AppText>
			</View>
			<AuthRequiredModal visible={authRequiredModal} onClose={() => setAuthRequiredModal(false)} />

			<Pressable onPress={handleSignOut}>
				<AppText>SignOut</AppText>
			</Pressable>
		</ScrollView>
	);
};

export default index;
