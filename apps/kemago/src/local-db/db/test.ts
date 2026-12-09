import { db } from "./index";
import { sql } from "drizzle-orm";

export async function testDatabase() {
	try {
		const result = await db.all(sql`SELECT name FROM sqlite_master WHERE type = 'table'`);

		console.log("SQLite Connected!");
		console.log("Tables:", result);
	} catch (error) {
		console.error("SQLite Error:", error);
	}
}
