import "dotenv/config";
import { betterAuth } from "better-auth";
import { drizzleAdapter } from "better-auth/adapters/drizzle";
import { jwt } from "better-auth/plugins";
import { expo } from "@better-auth/expo";
import { db } from "../db";
import { schema } from "../db/schema";

 

export const auth = betterAuth({
  baseURL: process.env.BETTER_AUTH_URL,
  secret: process.env.BETTER_AUTH_SECRET,

  database: drizzleAdapter(db, {
    provider: "pg",
    schema,
  }),

  trustedOrigins: [
    "http://localhost:3000",
    "http://127.0.0.1:3000",
    "http://192.168.1.52:3000",
    "http://192.168.1.52:8081",
    "http://192.168.1.35:8081",
    "kemago://",
  ],
  session: {
      expiresIn: 60 * 60 * 24 * 30,
      updateAge: 60 * 60 * 24,
  },
  emailAndPassword: {
    enabled: true,
  },

  plugins: [expo(), 
   jwt({
        jwt: {
        issuer: process.env.BETTER_AUTH_URL,
        audience: process.env.BETTER_AUTH_URL,
        expirationTime: "7d",
        },
    }),
  ],
});