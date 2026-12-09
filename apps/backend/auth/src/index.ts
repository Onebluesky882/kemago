import { Hono } from "hono";
import { cors } from "hono/cors";
import getMeSession from "./routes/getMeSession";
import otpRoute from "./routes/otpEmail";
import { auth } from "./utils/auth";
import "dotenv/config";

const app = new Hono();

app.use(
	"/api/*",
	cors({
		origin: "*",
		allowMethods: ["GET", "POST", "OPTIONS"],
		allowHeaders: ["Content-Type", "Authorization"],
		credentials: true,
	}),
);

app.route("/api/auth", otpRoute);
app.route("/api/me", getMeSession);

app.all("/api/auth/*", async (c) => {
	return auth.handler(c.req.raw);
});

 
const port = Number(process.env.PORT ?? 3000);

export default {
	port,
	hostname: "0.0.0.0",
	fetch: app.fetch,
};
