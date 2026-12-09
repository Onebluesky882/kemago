import { View, ScrollView, Pressable, Image, Modal } from "react-native";

import { AppText } from "@/components/ui/AppText";
import { activities, categories, events, users } from "@/mock/homepage";
import EventComming from "@/components/homepage/EventComming";
import Greeting from "@/components/homepage/Greeting";
import ReelsNerby from "@/components/homepage/ReelsNerby";
import Search from "@/components/homepage/Search";
import Categories from "@/components/homepage/Categories";
import Activities from "@/components/homepage/Activities";
import { useCallback, useEffect, useState } from "react";
import LocationModal from "@/components/location/LocationModal";
import { authClient } from "@/lib/auth-client";
import { useFocusEffect, useRouter } from "expo-router";
import { testDatabase } from "@/local-db/db/test";
import type { User } from "better-auth/types";
import { Ionicons } from "@expo/vector-icons";
import CameraPreview from "@/features/camera/components/CameraPreview";
import CameraScreen from "@/features/camera/screen/CameraScreen";
export default function HomeScreen() {
	const [openLocationModal, setopenLocationModal] = useState(false);
	const [user, setUser] = useState<User | null>(null);
	const [loading, setLoading] = useState(false);
	const router = useRouter();
	// test local db
	//useEffect(() => {
	//  testDatabase();
	// },[]);

	useFocusEffect(
		useCallback(() => {
			let active = true;
			const getUser = async () => {
				try {
					const res = await authClient.getSession();
					const token = await authClient.token();

					console.log(token);
					console.log("G0_API_URL", process.env.EXPO_PUBLIC_API_URL);
					
					if (active) {
						setUser(res.data?.user ?? null);
					}
				} catch (error) {
					console.error("Get session error:", error);
					if (active) setUser(null);
				} finally {
					if (active) setLoading(false);
				}
			};
			getUser();
			return () => {
				active = false;
			};
		}, []),
	);

	return (
		<ScrollView className="  bg-[#FFFDF8]" showsVerticalScrollIndicator={false}>
			<View className="px-5   pb-10 ">
				{/* Header */}
				<View className="flex-row items-center justify-between">
					<View>
						<AppText className="text-2xl text-sport-neon" weight="bold">
							KEMAGO.
						</AppText>
					</View>

					<Pressable className="h-11 w-11 items-center justify-center rounded-full bg-orange-100">
						<AppText className="text-xl">🔔</AppText>
					</Pressable>
				</View>

				{/* Greeting */}
				<Greeting
					user={user?.name ?? "Guest"}
					city={""}
					country={""}
					onPress={() => setopenLocationModal(true)}
				/>
				{/* upload story  */}
				<CameraScreen />

				{/* reels nerby */}
				<ReelsNerby users={users} />

				{/* Search */}
				<Search />

				{/* Categories */}
				<Categories categories={categories} />

				{/* Activities */}
				<Activities activities={activities} />

				{/* Events */}
				<EventComming events={events} />

				{/* Bottom Message */}
				<View className="mt-10 items-center rounded-3xl bg-orange-100 p-6">
					<AppText className="text-2xl">💪</AppText>

					<AppText className="mt-2 text-lg text-gray-900" weight="bold">
						Better Together
					</AppText>

					<AppText className="mt-2 text-center text-sm text-gray-600">
						ออกกำลังกายกับเพื่อน สนุกกว่าออกกำลังกายคนเดียว
					</AppText>
				</View>
			</View>
			{openLocationModal && <LocationModal openLocationModal={setopenLocationModal} />}
		</ScrollView>
	);
}
